//! vord-video: la parte video di Vord Cockpit (al posto di ffmpeg).
//!
//! Cattura il rettangolo degli schermi dal monitor virtuale (Desktop Duplication), lo converte in NV12 sulla scheda
//! video e lo codifica in H.264 col codificatore della scheda (Media Foundation). L'uscita è H.264 «annex B» su stdout,
//! come faceva ffmpeg. Su stdin, una riga per comando, al volo:
//!   banda <kbit/s>   cambia la banda
//!   fps <n>          cambia i fotogrammi al secondo
//!   idr              manda subito un fotogramma intero
//!   fine             chiude con calma (anche stdin chiuso vuol dire fine)
//! Le righe di stato vanno su stderr.

mod cattura;
mod codifica;

use std::collections::HashMap;
use std::io::{BufRead, Write};
use std::sync::mpsc;
use std::time::{Duration, Instant};

use windows::core::Result;
use windows::Win32::Graphics::Dxgi::{CreateDXGIFactory1, IDXGIFactory1};
use windows::Win32::Media::MediaFoundation::{MFShutdown, MFStartup, MFSTARTUP_FULL, MF_VERSION};
use windows::Win32::Media::timeBeginPeriod;
use windows::Win32::System::Com::{CoInitializeEx, COINIT_MULTITHREADED};

const USO: &str = "uso: vord-video --scheda A --uscita U --rett x,y,w,h [--fps 60] [--banda 6000] [--software] \
[--fotogrammi N] [--file uscita.h264]\n     vord-video --elenca";

enum Comando {
    Banda(u32),
    Fps(u32),
    Idr,
    Fine,
}

struct Opzioni {
    scheda: u32,
    uscita: u32,
    rett: cattura::Rett,
    fps: u32,
    banda: u32,
    software: bool,
    fotogrammi: u64,
    file: Option<String>,
}

fn leggi_opzioni() -> std::result::Result<Option<Opzioni>, String> {
    let a: Vec<String> = std::env::args().skip(1).collect();
    if a.iter().any(|x| x == "--elenca") {
        return Ok(None);
    }
    let mut o = Opzioni {
        scheda: 0,
        uscita: 0,
        rett: cattura::Rett { x: 0, y: 0, w: 0, h: 0 },
        fps: 60,
        banda: 6000,
        software: false,
        fotogrammi: 0,
        file: None,
    };
    let mut i = 0;
    let num = |s: Option<&String>| -> std::result::Result<u64, String> {
        s.ok_or("manca un valore")?.parse::<u64>().map_err(|e| e.to_string())
    };
    while i < a.len() {
        match a[i].as_str() {
            "--scheda" => o.scheda = num(a.get(i + 1))? as u32,
            "--uscita" => o.uscita = num(a.get(i + 1))? as u32,
            "--fps" => o.fps = num(a.get(i + 1))? as u32,
            "--banda" => o.banda = num(a.get(i + 1))? as u32,
            "--fotogrammi" => o.fotogrammi = num(a.get(i + 1))?,
            "--file" => o.file = a.get(i + 1).cloned(),
            "--software" => {
                o.software = true;
                i += 1;
                continue;
            }
            "--rett" => {
                let v: Vec<u32> = a.get(i + 1).ok_or("manca il rettangolo")?.split(',').filter_map(|x| x.parse().ok()).collect();
                if v.len() != 4 {
                    return Err("--rett vuole x,y,w,h".into());
                }
                // NV12 e H.264 vogliono misure pari
                o.rett = cattura::Rett { x: v[0], y: v[1], w: v[2] & !1, h: v[3] & !1 };
            }
            x => return Err(format!("opzione sconosciuta: {x}")),
        }
        i += 2;
    }
    if o.rett.w < 16 || o.rett.h < 16 || o.fps == 0 || o.banda == 0 {
        return Err("rettangolo, fps o banda mancanti".into());
    }
    Ok(Some(o))
}

fn elenca() -> Result<()> {
    unsafe {
        let fabbrica: IDXGIFactory1 = CreateDXGIFactory1()?;
        let mut i = 0;
        while let Ok(scheda) = fabbrica.EnumAdapters1(i) {
            let d = scheda.GetDesc1()?;
            println!("scheda {i}: {} (vendor {:04x}, {} MB)", cattura::testo(&d.Description), d.VendorId, d.DedicatedVideoMemory >> 20);
            let mut j = 0;
            while let Ok(u) = scheda.EnumOutputs(j) {
                let o = u.GetDesc()?;
                let r = o.DesktopCoordinates;
                println!("  uscita {j}: {} {}x{} in ({},{})", cattura::testo(&o.DeviceName), r.right - r.left, r.bottom - r.top, r.left, r.top);
                j += 1;
            }
            i += 1;
        }
    }
    Ok(())
}

fn comandi(tx: mpsc::Sender<Comando>, fine_a_stdin_chiuso: bool) {
    for riga in std::io::stdin().lock().lines() {
        let Ok(riga) = riga else { break };
        let p: Vec<&str> = riga.split_whitespace().collect();
        let c = match p.as_slice() {
            ["banda", n] => n.parse().ok().map(Comando::Banda),
            ["fps", n] => n.parse().ok().filter(|&f: &u32| (1..=120).contains(&f)).map(Comando::Fps),
            ["idr"] => Some(Comando::Idr),
            ["fine"] => Some(Comando::Fine),
            _ => None,
        };
        match c {
            Some(c) => {
                if tx.send(c).is_err() {
                    return;
                }
            }
            None => eprintln!("vord-video: comando sconosciuto: {riga}"),
        }
    }
    if fine_a_stdin_chiuso {
        let _ = tx.send(Comando::Fine); // stdin chiuso: l'agent se n'è andato
    }
}

fn main() {
    let o = match leggi_opzioni() {
        Ok(o) => o,
        Err(e) => {
            eprintln!("vord-video: {e}\n{USO}");
            std::process::exit(2);
        }
    };
    let r = match o {
        None => elenca(),
        Some(o) => gira(o),
    };
    if let Err(e) = r {
        eprintln!("vord-video: errore: {e}");
        std::process::exit(1);
    }
}

fn gira(o: Opzioni) -> Result<()> {
    unsafe {
        CoInitializeEx(None, COINIT_MULTITHREADED).ok()?;
        MFStartup(MF_VERSION, MFSTARTUP_FULL)?;
        timeBeginPeriod(1); // sleep di 1 ms invece di 15
    }
    let fps = o.fps;
    let (w, h) = (o.rett.w, o.rett.h);
    let mut cat = cattura::Cattura::nuova(o.scheda, o.uscita, o.rett, fps)?;
    eprintln!("vord-video: scheda {} ({}), {w}x{h} a {fps} fps, {} kbit/s", o.scheda, cat.nome_scheda, o.banda);
    let mut cod = codifica::Codificatore::nuovo(&cat.device, &cat.ctx, cat.luid, w, h, fps, o.banda, o.software)?;
    eprintln!("vord-video: codifica con {}", cod.nome);

    let mut out: Box<dyn Write> = match &o.file {
        Some(f) => Box::new(std::io::BufWriter::new(std::fs::File::create(f).expect("file di uscita"))),
        None => Box::new(std::io::stdout().lock()),
    };
    let (tx, rx) = mpsc::channel();
    // con --file (prove a mano) stdin chiuso non vuol dire fine
    let fine_a_stdin_chiuso = o.file.is_none();
    std::thread::spawn(move || comandi(tx, fine_a_stdin_chiuso));

    let inizio = Instant::now();
    let mut periodo = Duration::from_nanos(1_000_000_000 / fps as u64);
    let mut prossimo = inizio;
    let mut sup = 0usize;
    let mut partenze: HashMap<i64, Instant> = HashMap::new();
    let mut fuori = Vec::new();
    // statistiche ogni 5 s
    let (mut st_t, mut st_fot, mut st_byte, mut st_persi, mut st_nuovi) = (Instant::now(), 0u64, 0u64, 0u64, 0u64);
    let (mut rit_tot, mut rit_max) = (Duration::ZERO, Duration::ZERO);
    let mut mandati = 0u64;
    let mut ultimo_errore = Instant::now() - Duration::from_secs(10);

    'giro: loop {
        while let Ok(c) = rx.try_recv() {
            match c {
                Comando::Banda(k) => {
                    cod.banda(k);
                    eprintln!("vord-video: banda {k} kbit/s");
                }
                Comando::Fps(f) => {
                    periodo = Duration::from_nanos(1_000_000_000 / f as u64);
                    eprintln!("vord-video: {f} fps");
                }
                Comando::Idr => cod.fotogramma_intero(),
                Comando::Fine => break 'giro,
            }
        }

        let adesso = Instant::now();
        if let Err(e) = cat.prendi() {
            // schermata di sicurezza, monitor spento…: si continua a mandare l'ultima immagine e si riprova
            if ultimo_errore.elapsed() > Duration::from_secs(5) {
                eprintln!("vord-video: cattura: {e}");
                ultimo_errore = Instant::now();
            }
        }
        if cod.pronto() {
            let tempo = (adesso - inizio).as_nanos() as i64 / 100;
            cat.converti(sup)?;
            cod.manda(&cat.nv12[sup], tempo, periodo.as_nanos() as i64 / 100, &mut fuori)?;
            partenze.insert(tempo, adesso);
            sup = (sup + 1) % cattura::SUPERFICI;
            mandati += 1;
        } else {
            st_persi += 1;
        }

        prossimo += periodo;
        loop {
            cod.eventi(&mut fuori)?;
            for u in fuori.drain(..) {
                if codifica::scrivi(&mut out, &u.dati).is_err() {
                    break 'giro; // chi legge se n'è andato
                }
                st_fot += 1;
                st_byte += u.dati.len() as u64;
                if let Some(t0) = partenze.remove(&u.tempo) {
                    let r = t0.elapsed();
                    rit_tot += r;
                    rit_max = rit_max.max(r);
                }
            }
            if Instant::now() >= prossimo {
                break;
            }
            std::thread::sleep(Duration::from_millis(1));
        }
        if Instant::now() > prossimo + periodo {
            prossimo = Instant::now(); // in ritardo di più di un fotogramma: niente raffiche per recuperare
        }
        if partenze.len() > 240 {
            partenze.clear();
        }

        if st_t.elapsed() >= Duration::from_secs(5) {
            let s = st_t.elapsed().as_secs_f64();
            let nuovi = cat.fotogrammi_nuovi - st_nuovi;
            eprintln!(
                "vord-video: {:.1} fps, {:.2} Mbit/s, codifica {:.1} ms (max {:.1}), schermo nuovo {:.0}/s, saltati {}",
                st_fot as f64 / s,
                st_byte as f64 * 8.0 / s / 1e6,
                if st_fot > 0 { rit_tot.as_secs_f64() * 1000.0 / st_fot as f64 } else { 0.0 },
                rit_max.as_secs_f64() * 1000.0,
                nuovi as f64 / s,
                st_persi
            );
            st_nuovi = cat.fotogrammi_nuovi;
            (st_t, st_fot, st_byte, st_persi, rit_tot, rit_max) = (Instant::now(), 0, 0, 0, Duration::ZERO, Duration::ZERO);
        }
        if o.fotogrammi > 0 && mandati >= o.fotogrammi {
            break;
        }
    }

    cod.chiudi(&mut fuori);
    for u in fuori.drain(..) {
        let _ = codifica::scrivi(&mut out, &u.dati);
    }
    let _ = out.flush();
    drop(cod);
    drop(cat);
    unsafe {
        let _ = MFShutdown();
    }
    eprintln!("vord-video: chiuso con calma");
    Ok(())
}
