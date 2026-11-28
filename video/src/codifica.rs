//! Codifica H.264 con Media Foundation: prima il codificatore della scheda video (NVIDIA, AMD o Intel, lo stesso
//! adattatore della cattura, così la superficie NV12 non si sposta), altrimenti quello software di Windows.
//! Banda e fotogramma intero si cambiano al volo con ICodecAPI, senza fermare niente.

use std::io::Write;
use windows::core::{Interface, Result, GUID, VARIANT};
use windows::Win32::Graphics::Direct3D11::*;
use windows::Win32::Media::MediaFoundation::*;
use windows::Win32::System::Com::{CoCreateInstance, CoTaskMemFree, CLSCTX_INPROC_SERVER};

pub struct Uscita {
    pub dati: Vec<u8>,
    pub tempo: i64, // tempo del campione (100 ns), per misurare il ritardo
}

pub struct Codificatore {
    t: IMFTransform,
    api: Option<ICodecAPI>,
    eventi: Option<IMFMediaEventGenerator>, // solo per quelli della scheda (asincroni)
    pub nome: String,
    pub scheda: bool,
    crediti: u32, // quante volte il codificatore asincrono ha chiesto un fotogramma
    w: u32,
    h: u32,
    staging: Option<ID3D11Texture2D>,
    ctx: ID3D11DeviceContext,
    _gestore: Option<IMFDXGIDeviceManager>,
}

fn tipo_video(sotto: &GUID, w: u32, h: u32, fps: u32) -> Result<IMFMediaType> {
    unsafe {
        let m = MFCreateMediaType()?;
        m.SetGUID(&MF_MT_MAJOR_TYPE, &MFMediaType_Video)?;
        m.SetGUID(&MF_MT_SUBTYPE, sotto)?;
        m.SetUINT64(&MF_MT_FRAME_SIZE, ((w as u64) << 32) | h as u64)?;
        m.SetUINT64(&MF_MT_FRAME_RATE, ((fps as u64) << 32) | 1)?;
        m.SetUINT64(&MF_MT_PIXEL_ASPECT_RATIO, (1u64 << 32) | 1)?;
        m.SetUINT32(&MF_MT_INTERLACE_MODE, MFVideoInterlace_Progressive.0 as u32)?;
        // stessi colori della conversione (BT.709, 16-235), scritti nel flusso perché il tablet li legga giusti
        m.SetUINT32(&MF_MT_VIDEO_PRIMARIES, MFVideoPrimaries_BT709.0 as u32)?;
        m.SetUINT32(&MF_MT_TRANSFER_FUNCTION, MFVideoTransFunc_709.0 as u32)?;
        m.SetUINT32(&MF_MT_YUV_MATRIX, MFVideoTransferMatrix_BT709.0 as u32)?;
        m.SetUINT32(&MF_MT_VIDEO_NOMINAL_RANGE, MFNominalRange_16_235.0 as u32)?;
        Ok(m)
    }
}

fn nome_mft(a: &IMFActivate) -> String {
    unsafe {
        let mut p = windows::core::PWSTR::null();
        let mut n = 0;
        if a.GetAllocatedString(&MFT_FRIENDLY_NAME_Attribute, &mut p, &mut n).is_ok() && !p.is_null() {
            let s = p.to_string().unwrap_or_default();
            CoTaskMemFree(Some(p.0 as _));
            return s;
        }
    }
    "?".into()
}

/// codificatori della scheda video su quell'adattatore (LUID)
fn della_scheda(luid: i64) -> Result<Vec<(String, IMFActivate)>> {
    let ingresso = MFT_REGISTER_TYPE_INFO { guidMajorType: MFMediaType_Video, guidSubtype: MFVideoFormat_NV12 };
    let uscita = MFT_REGISTER_TYPE_INFO { guidMajorType: MFMediaType_Video, guidSubtype: MFVideoFormat_H264 };
    let mut v = Vec::new();
    unsafe {
        let mut p: *mut Option<IMFActivate> = std::ptr::null_mut();
        let mut n = 0u32;
        MFTEnumEx(
            MFT_CATEGORY_VIDEO_ENCODER,
            MFT_ENUM_FLAG(MFT_ENUM_FLAG_HARDWARE.0 | MFT_ENUM_FLAG_SORTANDFILTER.0),
            Some(&ingresso),
            Some(&uscita),
            &mut p,
            &mut n,
        )?;
        if !p.is_null() {
            for a in std::slice::from_raw_parts_mut(p, n as usize) {
                if let Some(a) = a.take() {
                    let mut b = [0u8; 8];
                    let stesso = match a.GetBlob(&MFT_ENUM_ADAPTER_LUID, &mut b, None) {
                        Ok(()) => i64::from_le_bytes(b) == luid,
                        Err(_) => true, // senza LUID si prova lo stesso: se è di un'altra scheda, fallisce dopo
                    };
                    let nome = nome_mft(&a);
                    if stesso {
                        v.push((nome, a));
                    } else {
                        eprintln!("vord-video: {nome} è di un'altra scheda, salto");
                    }
                }
            }
            CoTaskMemFree(Some(p as _));
        }
    }
    Ok(v)
}

fn imposta(api: &ICodecAPI, chiave: &GUID, v: VARIANT, cosa: &str) {
    if let Err(e) = unsafe { api.SetValue(chiave, &v) } {
        eprintln!("vord-video: il codificatore non accetta {cosa}: {e}");
    }
}

impl Codificatore {
    pub fn nuovo(
        device: &ID3D11Device,
        ctx: &ID3D11DeviceContext,
        luid: i64,
        w: u32,
        h: u32,
        fps: u32,
        kbit: u32,
        solo_software: bool,
    ) -> Result<Self> {
        if !solo_software {
            for (nome, a) in della_scheda(luid)? {
                match Self::scheda(device, ctx, &a, &nome, w, h, fps, kbit) {
                    Ok(c) => return Ok(c),
                    Err(e) => eprintln!("vord-video: {nome} non parte: {e}"),
                }
            }
        }
        if !solo_software {
            eprintln!("vord-video: nessun codificatore della scheda video, uso quello software di Windows");
        }
        Self::software(ctx, device, w, h, fps, kbit)
    }

    fn regola(api: &ICodecAPI, fps: u32, kbit: u32) {
        imposta(api, &CODECAPI_AVEncCommonRateControlMode, VARIANT::from(eAVEncCommonRateControlMode_CBR.0 as u32), "CBR");
        Self::imposta_banda(api, kbit);
        imposta(api, &CODECAPI_AVLowLatencyMode, VARIANT::from(true), "il ritardo basso");
        // un fotogramma intero al secondo: dopo un intoppo di rete si riparte subito
        imposta(api, &CODECAPI_AVEncMPVGOPSize, VARIANT::from(fps), "il GOP");
        // il più veloce: gli MFD non chiedono qualità da film e la scheda video serve a DCS (niente B-frame già col
        // ritardo basso: NVIDIA rifiuta di impostarli a mano)
        imposta(api, &CODECAPI_AVEncCommonQualityVsSpeed, VARIANT::from(0u32), "la velocità");
    }

    #[allow(clippy::too_many_arguments)]
    fn scheda(device: &ID3D11Device, ctx: &ID3D11DeviceContext, a: &IMFActivate, nome: &str, w: u32, h: u32, fps: u32, kbit: u32) -> Result<Self> {
        unsafe {
            let t: IMFTransform = a.ActivateObject()?;
            let attr = t.GetAttributes()?;
            attr.SetUINT32(&MF_TRANSFORM_ASYNC_UNLOCK, 1)?;
            let _ = attr.SetUINT32(&MF_LOW_LATENCY, 1);

            let mut gettone = 0u32;
            let mut gestore = None;
            MFCreateDXGIDeviceManager(&mut gettone, &mut gestore)?;
            let gestore = gestore.unwrap();
            gestore.ResetDevice(device, gettone)?;
            t.ProcessMessage(MFT_MESSAGE_SET_D3D_MANAGER, gestore.as_raw() as usize)?;

            let api: ICodecAPI = t.cast()?;
            Self::regola(&api, fps, kbit);

            let out = tipo_video(&MFVideoFormat_H264, w, h, fps)?;
            out.SetUINT32(&MF_MT_AVG_BITRATE, kbit * 1000)?;
            out.SetUINT32(&MF_MT_MPEG2_PROFILE, eAVEncH264VProfile_High.0 as u32)?;
            t.SetOutputType(0, &out, 0)?;
            t.SetInputType(0, &tipo_video(&MFVideoFormat_NV12, w, h, fps)?, 0)?;

            t.ProcessMessage(MFT_MESSAGE_NOTIFY_BEGIN_STREAMING, 0)?;
            t.ProcessMessage(MFT_MESSAGE_NOTIFY_START_OF_STREAM, 0)?;
            eprintln!("vord-video: codificatore della scheda video: {nome}");
            Ok(Codificatore {
                eventi: Some(t.cast()?),
                t,
                api: Some(api),
                nome: nome.to_string(),
                scheda: true,
                crediti: 0,
                w,
                h,
                staging: None,
                ctx: ctx.clone(),
                _gestore: Some(gestore),
            })
        }
    }

    fn software(ctx: &ID3D11DeviceContext, device: &ID3D11Device, w: u32, h: u32, fps: u32, kbit: u32) -> Result<Self> {
        unsafe {
            let t: IMFTransform = CoCreateInstance(&CLSID_MSH264EncoderMFT, None, CLSCTX_INPROC_SERVER)?;
            let api: Option<ICodecAPI> = t.cast().ok();
            if let Some(api) = &api {
                Self::regola(api, fps, kbit);
            }
            let out = tipo_video(&MFVideoFormat_H264, w, h, fps)?;
            out.SetUINT32(&MF_MT_AVG_BITRATE, kbit * 1000)?;
            out.SetUINT32(&MF_MT_MPEG2_PROFILE, eAVEncH264VProfile_Main.0 as u32)?;
            t.SetOutputType(0, &out, 0)?;
            t.SetInputType(0, &tipo_video(&MFVideoFormat_NV12, w, h, fps)?, 0)?;
            t.ProcessMessage(MFT_MESSAGE_NOTIFY_BEGIN_STREAMING, 0)?;
            t.ProcessMessage(MFT_MESSAGE_NOTIFY_START_OF_STREAM, 0)?;

            let d = D3D11_TEXTURE2D_DESC {
                Width: w,
                Height: h,
                MipLevels: 1,
                ArraySize: 1,
                Format: windows::Win32::Graphics::Dxgi::Common::DXGI_FORMAT_NV12,
                SampleDesc: windows::Win32::Graphics::Dxgi::Common::DXGI_SAMPLE_DESC { Count: 1, Quality: 0 },
                Usage: D3D11_USAGE_STAGING,
                BindFlags: 0,
                CPUAccessFlags: D3D11_CPU_ACCESS_READ.0 as u32,
                MiscFlags: 0,
            };
            let mut st = None;
            device.CreateTexture2D(&d, None, Some(&mut st))?;
            eprintln!("vord-video: codificatore software di Windows");
            Ok(Codificatore {
                t,
                api,
                eventi: None,
                nome: "Microsoft H.264 (software)".into(),
                scheda: false,
                crediti: 1,
                w,
                h,
                staging: st,
                ctx: ctx.clone(),
                _gestore: None,
            })
        }
    }

    pub fn banda(&self, kbit: u32) {
        if let Some(api) = &self.api {
            Self::imposta_banda(api, kbit);
        }
    }

    /// imposta_banda: media, massimo e buffer di un quarto di secondo (ritardo basso). Provato su NVIDIA: scendere è
    /// subito; risalire prende qualche secondo; sotto un certo valore decide il contenuto (qualità minima).
    fn imposta_banda(api: &ICodecAPI, kbit: u32) {
        let bit = kbit * 1000;
        imposta(api, &CODECAPI_AVEncCommonMeanBitRate, VARIANT::from(bit), "la banda");
        imposta(api, &CODECAPI_AVEncCommonMaxBitRate, VARIANT::from(bit), "la banda massima");
        imposta(api, &CODECAPI_AVEncCommonBufferSize, VARIANT::from(bit / 4), "il buffer della banda");
    }

    pub fn fotogramma_intero(&self) {
        if let Some(api) = &self.api {
            imposta(api, &CODECAPI_AVEncVideoForceKeyFrame, VARIANT::from(1u32), "il fotogramma intero");
        }
    }

    /// pronto: il codificatore vuole un fotogramma adesso?
    pub fn pronto(&self) -> bool {
        self.crediti > 0
    }

    /// manda: la superficie NV12 con il suo tempo (100 ns); le uscite pronte finiscono in «fuori»
    pub fn manda(&mut self, sup: &ID3D11Texture2D, tempo: i64, durata: i64, fuori: &mut Vec<Uscita>) -> Result<()> {
        unsafe {
            let campione = MFCreateSample()?;
            if self.scheda {
                let buf = MFCreateDXGISurfaceBuffer(&ID3D11Texture2D::IID, sup, 0, false)?;
                if let Ok(b2) = buf.cast::<IMF2DBuffer>() {
                    buf.SetCurrentLength(b2.GetContiguousLength()?)?;
                }
                campione.AddBuffer(&buf)?;
            } else {
                // software: la superficie scende in memoria (NV12: righe Y, poi righe UV)
                let st = self.staging.as_ref().unwrap();
                self.ctx.CopyResource(st, sup);
                let mut m = D3D11_MAPPED_SUBRESOURCE::default();
                self.ctx.Map(st, 0, D3D11_MAP_READ, 0, Some(&mut m))?;
                let (w, h) = (self.w as usize, self.h as usize);
                let tot = w * h * 3 / 2;
                let buf = MFCreateMemoryBuffer(tot as u32)?;
                let mut p = std::ptr::null_mut();
                buf.Lock(&mut p, None, None)?;
                let src = m.pData as *const u8;
                let passo = m.RowPitch as usize;
                for r in 0..(h + h / 2) {
                    std::ptr::copy_nonoverlapping(src.add(r * passo), p.add(r * w), w);
                }
                buf.Unlock()?;
                self.ctx.Unmap(st, 0);
                buf.SetCurrentLength(tot as u32)?;
                campione.AddBuffer(&buf)?;
            }
            campione.SetSampleTime(tempo)?;
            campione.SetSampleDuration(durata)?;
            self.t.ProcessInput(0, &campione, 0)?;
            self.crediti = self.crediti.saturating_sub(1);
            if !self.scheda {
                self.crediti = 1;
                self.tira_fuori(fuori)?;
            }
        }
        Ok(())
    }

    /// eventi: per quelli della scheda, legge senza aspettare cosa è successo (fotogrammi chiesti, uscite pronte)
    pub fn eventi(&mut self, fuori: &mut Vec<Uscita>) -> Result<bool> {
        let Some(g) = self.eventi.clone() else { return Ok(false) };
        let mut finito = false;
        loop {
            let ev = match unsafe { g.GetEvent(MF_EVENT_FLAG_NO_WAIT) } {
                Ok(e) => e,
                Err(e) if e.code() == MF_E_NO_EVENTS_AVAILABLE => break,
                Err(e) => return Err(e),
            };
            match unsafe { ev.GetType()? } as i32 {
                x if x == METransformNeedInput.0 => self.crediti += 1,
                x if x == METransformHaveOutput.0 => self.tira_fuori(fuori)?,
                x if x == METransformDrainComplete.0 => finito = true,
                _ => {}
            }
        }
        Ok(finito)
    }

    fn tira_fuori(&mut self, fuori: &mut Vec<Uscita>) -> Result<()> {
        unsafe {
            let info = self.t.GetOutputStreamInfo(0)?;
            let da_sola = info.dwFlags & (MFT_OUTPUT_STREAM_PROVIDES_SAMPLES.0 as u32 | MFT_OUTPUT_STREAM_CAN_PROVIDE_SAMPLES.0 as u32) != 0;
            loop {
                let mut campione = None;
                if !da_sola {
                    let s = MFCreateSample()?;
                    let dim = if info.cbSize > 0 { info.cbSize } else { self.w * self.h * 2 };
                    s.AddBuffer(&MFCreateMemoryBuffer(dim)?)?;
                    campione = Some(s);
                }
                let mut b = [MFT_OUTPUT_DATA_BUFFER {
                    dwStreamID: 0,
                    pSample: std::mem::ManuallyDrop::new(campione),
                    dwStatus: 0,
                    pEvents: std::mem::ManuallyDrop::new(None),
                }];
                let mut stato = 0u32;
                let r = self.t.ProcessOutput(0, &mut b, &mut stato);
                let s = std::mem::ManuallyDrop::take(&mut b[0].pSample);
                drop(std::mem::ManuallyDrop::take(&mut b[0].pEvents));
                match r {
                    Ok(()) => {}
                    Err(e) if e.code() == MF_E_TRANSFORM_NEED_MORE_INPUT => return Ok(()),
                    Err(e) if e.code() == MF_E_TRANSFORM_STREAM_CHANGE => {
                        let t = self.t.GetOutputAvailableType(0, 0)?;
                        self.t.SetOutputType(0, &t, 0)?;
                        continue;
                    }
                    Err(e) => return Err(e),
                }
                if let Some(s) = s {
                    let tempo = s.GetSampleTime().unwrap_or(0);
                    let buf = s.ConvertToContiguousBuffer()?;
                    let mut p = std::ptr::null_mut();
                    let mut n = 0u32;
                    buf.Lock(&mut p, None, Some(&mut n))?;
                    let dati = std::slice::from_raw_parts(p, n as usize).to_vec();
                    buf.Unlock()?;
                    fuori.push(Uscita { dati, tempo });
                }
                if self.scheda {
                    return Ok(()); // asincrono: un'uscita per evento
                }
            }
        }
    }

    /// chiudi: svuota il codificatore con calma (al massimo 2 s) e lo ferma
    pub fn chiudi(&mut self, fuori: &mut Vec<Uscita>) {
        unsafe {
            let _ = self.t.ProcessMessage(MFT_MESSAGE_NOTIFY_END_OF_STREAM, 0);
            let _ = self.t.ProcessMessage(MFT_MESSAGE_COMMAND_DRAIN, 0);
            if self.scheda {
                let fine = std::time::Instant::now() + std::time::Duration::from_secs(2);
                while std::time::Instant::now() < fine {
                    match self.eventi(fuori) {
                        Ok(true) | Err(_) => break,
                        Ok(false) => std::thread::sleep(std::time::Duration::from_millis(5)),
                    }
                }
            } else {
                let _ = self.tira_fuori(fuori);
            }
            let _ = self.t.ProcessMessage(MFT_MESSAGE_NOTIFY_END_STREAMING, 0);
        }
    }
}

/// scrivi: un fotogramma codificato su stdout, seguito da un AUD così l'agent stacca subito l'ultima NAL
/// (il suo divisore la libera solo quando vede il codice d'inizio dopo)
pub fn scrivi(o: &mut impl Write, dati: &[u8]) -> std::io::Result<()> {
    o.write_all(dati)?;
    o.write_all(&[0, 0, 0, 1, 9, 0xf0])?;
    o.flush()
}
