//! Cattura: Desktop Duplication del monitor virtuale, solo il rettangolo degli schermi, e conversione BGRA → NV12
//! sulla scheda video (Video Processor di D3D11). Niente lascia la scheda video.

use windows::core::{Interface, Result};
use windows::Win32::Foundation::{BOOL, HANDLE, HMODULE};
use windows::Win32::Graphics::Direct3D::{D3D_DRIVER_TYPE_UNKNOWN, D3D_FEATURE_LEVEL_11_0};
use windows::Win32::Graphics::Direct3D11::*;
use windows::Win32::Graphics::Dxgi::Common::*;
use windows::Win32::Graphics::Dxgi::*;

pub struct Rett {
    pub x: u32,
    pub y: u32,
    pub w: u32,
    pub h: u32,
}

/// Quante superfici NV12 girano: il codificatore può tenerne qualcuna mentre noi scriviamo la successiva
pub const SUPERFICI: usize = 4;

pub struct Cattura {
    pub device: ID3D11Device,
    pub ctx: ID3D11DeviceContext,
    pub luid: i64,
    pub nome_scheda: String,
    uscita: IDXGIOutput1,
    dup: Option<IDXGIOutputDuplication>,
    rett: Rett,
    bgra: ID3D11Texture2D,
    vctx: ID3D11VideoContext,
    vp: ID3D11VideoProcessor,
    ingresso: ID3D11VideoProcessorInputView,
    pub nv12: Vec<ID3D11Texture2D>,
    uscite_vp: Vec<ID3D11VideoProcessorOutputView>,
    pub fotogrammi_nuovi: u64,
}

pub fn testo(w: &[u16]) -> String {
    let n = w.iter().position(|&c| c == 0).unwrap_or(w.len());
    String::from_utf16_lossy(&w[..n])
}

fn tex(device: &ID3D11Device, w: u32, h: u32, formato: DXGI_FORMAT, bind: u32) -> Result<ID3D11Texture2D> {
    let d = D3D11_TEXTURE2D_DESC {
        Width: w,
        Height: h,
        MipLevels: 1,
        ArraySize: 1,
        Format: formato,
        SampleDesc: DXGI_SAMPLE_DESC { Count: 1, Quality: 0 },
        Usage: D3D11_USAGE_DEFAULT,
        BindFlags: bind,
        CPUAccessFlags: 0,
        MiscFlags: 0,
    };
    let mut t = None;
    unsafe { device.CreateTexture2D(&d, None, Some(&mut t))? };
    Ok(t.unwrap())
}

#[link(name = "gdi32")]
extern "system" {
    fn D3DKMTSetProcessSchedulingPriorityClass(processo: HANDLE, classe: i32) -> i32;
}

/// precedenza: con DCS che tiene la scheda al 99% il nostro lavoro (conversione, codifica) restava in coda dietro al
/// gioco, fino a 5 s a fotogramma (prova del 23/11). Come OBS, si chiede a Windows la precedenza sulla scheda video;
/// serve l'amministratore (l'agent lo è). VORD_PRIORITA: normale, alta, tempo-reale (predefinita: con «alta» il 23/11 si bloccava ancora).
fn precedenza(device: &ID3D11Device) {
    let (classe, nome) = match std::env::var("VORD_PRIORITA").as_deref() {
        Ok("normale") => return,
        Ok("alta") => (4, "alta"),
        _ => (5, "tempo reale"),
    };
    // GetCurrentProcess() è sempre -1
    let st = unsafe { D3DKMTSetProcessSchedulingPriorityClass(HANDLE(-1isize as _), classe) };
    let thr = unsafe { device.cast::<IDXGIDevice>().and_then(|d| d.SetGPUThreadPriority(7)) };
    eprintln!("vord-video: precedenza sulla scheda {nome}: processo {}, thread {}", if st == 0 { "ok".into() } else { format!("errore {st:#x}") }, if thr.is_ok() { "ok" } else { "no" });
}

impl Cattura {
    pub fn nuova(scheda: u32, uscita: u32, rett: Rett, fps: u32) -> Result<Self> {
        unsafe {
            let fabbrica: IDXGIFactory1 = CreateDXGIFactory1()?;
            let adattatore = fabbrica.EnumAdapters1(scheda)?;
            let desc = adattatore.GetDesc1()?;
            let luid = ((desc.AdapterLuid.HighPart as i64) << 32) | desc.AdapterLuid.LowPart as i64;
            let uscita: IDXGIOutput1 = adattatore.EnumOutputs(uscita)?.cast()?;

            let mut device = None;
            let mut ctx = None;
            D3D11CreateDevice(
                &adattatore,
                D3D_DRIVER_TYPE_UNKNOWN,
                HMODULE::default(),
                D3D11_CREATE_DEVICE_BGRA_SUPPORT | D3D11_CREATE_DEVICE_VIDEO_SUPPORT,
                Some(&[D3D_FEATURE_LEVEL_11_0]),
                D3D11_SDK_VERSION,
                Some(&mut device),
                None,
                Some(&mut ctx),
            )?;
            let device: ID3D11Device = device.unwrap();
            let ctx: ID3D11DeviceContext = ctx.unwrap();
            // il codificatore usa la stessa scheda da un altro thread
            let _ = device.cast::<ID3D11Multithread>()?.SetMultithreadProtected(true);
            precedenza(&device);

            let bgra = tex(&device, rett.w, rett.h, DXGI_FORMAT_B8G8R8A8_UNORM, (D3D11_BIND_RENDER_TARGET.0 | D3D11_BIND_SHADER_RESOURCE.0) as u32)?;

            let vdev: ID3D11VideoDevice = device.cast()?;
            let vctx: ID3D11VideoContext = ctx.cast()?;
            let cd = D3D11_VIDEO_PROCESSOR_CONTENT_DESC {
                InputFrameFormat: D3D11_VIDEO_FRAME_FORMAT_PROGRESSIVE,
                InputFrameRate: DXGI_RATIONAL { Numerator: fps, Denominator: 1 },
                InputWidth: rett.w,
                InputHeight: rett.h,
                OutputFrameRate: DXGI_RATIONAL { Numerator: fps, Denominator: 1 },
                OutputWidth: rett.w,
                OutputHeight: rett.h,
                Usage: D3D11_VIDEO_USAGE_OPTIMAL_SPEED,
            };
            let en = vdev.CreateVideoProcessorEnumerator(&cd)?;
            let vp = vdev.CreateVideoProcessor(&en, 0)?;
            // colori: RGB pieno in ingresso, YUV BT.709 «da studio» (16-235) in uscita, come dice il flusso H.264
            if let Ok(v1) = vctx.cast::<ID3D11VideoContext1>() {
                v1.VideoProcessorSetStreamColorSpace1(&vp, 0, DXGI_COLOR_SPACE_RGB_FULL_G22_NONE_P709);
                v1.VideoProcessorSetOutputColorSpace1(&vp, DXGI_COLOR_SPACE_YCBCR_STUDIO_G22_LEFT_P709);
            }
            vctx.VideoProcessorSetStreamAutoProcessingMode(&vp, 0, false);
            vctx.VideoProcessorSetStreamFrameFormat(&vp, 0, D3D11_VIDEO_FRAME_FORMAT_PROGRESSIVE);

            let ivd = D3D11_VIDEO_PROCESSOR_INPUT_VIEW_DESC {
                FourCC: 0,
                ViewDimension: D3D11_VPIV_DIMENSION_TEXTURE2D,
                Anonymous: D3D11_VIDEO_PROCESSOR_INPUT_VIEW_DESC_0 { Texture2D: D3D11_TEX2D_VPIV { MipSlice: 0, ArraySlice: 0 } },
            };
            let mut ingresso = None;
            vdev.CreateVideoProcessorInputView(&bgra, &en, &ivd, Some(&mut ingresso))?;

            let ovd = D3D11_VIDEO_PROCESSOR_OUTPUT_VIEW_DESC {
                ViewDimension: D3D11_VPOV_DIMENSION_TEXTURE2D,
                Anonymous: D3D11_VIDEO_PROCESSOR_OUTPUT_VIEW_DESC_0 { Texture2D: D3D11_TEX2D_VPOV { MipSlice: 0 } },
            };
            let mut nv12 = Vec::new();
            let mut uscite_vp = Vec::new();
            for _ in 0..SUPERFICI {
                let t = tex(&device, rett.w, rett.h, DXGI_FORMAT_NV12, D3D11_BIND_RENDER_TARGET.0 as u32)?;
                let mut v = None;
                vdev.CreateVideoProcessorOutputView(&t, &en, &ovd, Some(&mut v))?;
                nv12.push(t);
                uscite_vp.push(v.unwrap());
            }

            let mut c = Cattura {
                device,
                ctx,
                luid,
                nome_scheda: testo(&desc.Description),
                uscita,
                dup: None,
                rett,
                bgra,
                vctx,
                vp,
                ingresso: ingresso.unwrap(),
                nv12,
                uscite_vp,
                fotogrammi_nuovi: 0,
            };
            c.duplica()?;
            Ok(c)
        }
    }

    fn duplica(&mut self) -> Result<()> {
        self.dup = None;
        self.dup = Some(unsafe { self.uscita.DuplicateOutput(&self.device)? });
        Ok(())
    }

    /// prendi: se Windows ha un fotogramma nuovo, copia il rettangolo; altrimenti resta quello di prima
    pub fn prendi(&mut self) -> Result<()> {
        let dup = match &self.dup {
            Some(d) => d.clone(),
            None => return self.duplica(),
        };
        let mut info = DXGI_OUTDUPL_FRAME_INFO::default();
        let mut ris: Option<IDXGIResource> = None;
        match unsafe { dup.AcquireNextFrame(0, &mut info, &mut ris) } {
            Ok(()) => {
                let r = &self.rett;
                let scatola = D3D11_BOX { left: r.x, top: r.y, front: 0, right: r.x + r.w, bottom: r.y + r.h, back: 1 };
                let esito = (|| -> Result<()> {
                    let desk: ID3D11Texture2D = ris.unwrap().cast()?;
                    if info.AccumulatedFrames > 0 {
                        unsafe { self.ctx.CopySubresourceRegion(&self.bgra, 0, 0, 0, 0, &desk, 0, Some(&scatola)) };
                        self.fotogrammi_nuovi += 1;
                    }
                    Ok(())
                })();
                unsafe { dup.ReleaseFrame()? };
                esito
            }
            Err(e) if e.code() == DXGI_ERROR_WAIT_TIMEOUT => Ok(()),
            Err(e) if e.code() == DXGI_ERROR_ACCESS_LOST => {
                // cambio di risoluzione, schermata di sicurezza, DCS che passa a tutto schermo…: si ricomincia
                eprintln!("vord-video: duplicazione persa, la rifaccio");
                std::thread::sleep(std::time::Duration::from_millis(100));
                self.duplica()
            }
            Err(e) => Err(e),
        }
    }

    /// converti: l'immagine BGRA corrente nella superficie NV12 numero i
    pub fn converti(&self, i: usize) -> Result<()> {
        let mut s = D3D11_VIDEO_PROCESSOR_STREAM {
            Enable: BOOL(1),
            pInputSurface: std::mem::ManuallyDrop::new(Some(self.ingresso.clone())),
            ..Default::default()
        };
        let r = unsafe { self.vctx.VideoProcessorBlt(&self.vp, &self.uscite_vp[i], 0, std::slice::from_ref(&s)) };
        unsafe { std::mem::ManuallyDrop::drop(&mut s.pInputSurface) };
        r
    }
}
