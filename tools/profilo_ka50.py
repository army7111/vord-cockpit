"""Genera agent/profili/Ka-50.json e Ka-50_3.json (Ka-50 Black Shark 2 e 3: stessa cabina per questi pannelli).

Schermi esportati da DCS (Cockpit/Scripts/*/BAKE/init.lua): «Shkval» (IT-23, 4:3) e «ABRIS».
Comandi da clickabledata.lua e devices.lua (SHKVAL = 8, ABRIS = 9, PVI = 20; Button_n = 3000 + n), il 23/11.
Posizioni dalle figure del manuale di DCS (BS3 Flight Manual EN: 6-42 PVI-800, 7-1 ABRIS), in unità del pannello,
poi normalizzate (0-1). Le manopole si girano coi riquadri ◀ ▶ accanto («pomo» = dove si disegna il pomello);
senza «arg» la manopola è relativa (cursore dell'ABRIS: ogni tocco manda ±passo).
"""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


def manopola(k, gruppo, cx, cy, r, sx, dx, cmd, et_sx="◀", et_dx="▶", **a):
    """pomello in (cx, cy) di raggio r; sx/dx = angolo in alto a sinistra dei due riquadri (lato lato)"""
    pomo = (cx - r, cy - r, cx + r, cy + r)
    for i, et, (x0, y0, lato), d in [(gruppo + "_SX", et_sx, sx, -1), (gruppo + "_DX", et_dx, dx, 1)]:
        k(i, et, x0, y0, x0 + lato, y0 + lato, "manopola", cmd, gruppo=gruppo, dir=d, pomo_px=pomo, **a)


def pannello(box, t):
    """converte i «pomo_px» in frazioni del pannello"""
    for x in t:
        if "pomo_px" in x:
            x["pomo"] = norm(box, *x.pop("pomo_px"))
    return t


# --- Shkval (IT-23): schermo 4:3 e, sotto, luminosità e contrasto ---
SB = (0, 0, 200, 196)


def shkval():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=8, cmd=cmd, **norm(SB, x0, y0, x1, y1), **a))

    manopola(k, "BRT", 50, 163, 11, (14, 153, 20), (66, 153, 20), 3002, arg=406, passo=0.05, min=0.0, max=1.0)
    manopola(k, "CONTR", 150, 163, 11, (114, 153, 20), (166, 153, 20), 3003, arg=407, passo=0.05, min=0.0, max=1.0)
    scritte = [dict(testo="ЯРКОСТЬ", **norm(SB, 25, 179, 75, 189)), dict(testo="КОНТРАСТ", **norm(SB, 122, 179, 178, 189))]
    viti = [norm(SB, x, y, x, y) for x, y in [(7, 7), (193, 7), (7, 189), (193, 189)]]
    return dict(nome="SHKVAL", titolo="Shkval", tipo="mfd", schermo="Shkval", aspetto=SB[2] / SB[3],
                schermo_rett=norm(SB, 14, 12, 186, 141), tasti=pannello(SB, t), scritte=scritte, linee=[], viti=viti)


# --- ABRIS: schermo 3:4, 5 tasti sotto, luminosità a sinistra, cursore a destra ---
AB = (0, 0, 182, 268)


def abris():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=9, cmd=cmd, **norm(AB, x0, y0, x1, y1), **a))

    for i, cx in enumerate([61, 79, 97, 115, 133]):
        k(f"FSK{i+1}", "", cx - 7.5, 207, cx + 7.5, 221, "tasto", 3001 + i)
    manopola(k, "LUCE", 30, 222, 10, (8, 240, 22), (32, 240, 22), 3008, arg=517, passo=0.05, min=0.0, max=1.0)
    # cursore: gira (relativo, niente «arg») e si preme toccando il pomello
    manopola(k, "CURS", 160, 220, 12, (134, 240, 22), (158, 240, 22), 3006, passo=0.04)
    k("CURS_PREMI", "", 148, 208, 172, 232, "pomo", 3007, gruppo="CURS")
    scritte = []
    viti = [norm(AB, x, y, x, y) for x, y in [(8, 8), (174, 8), (8, 196), (174, 196)]]
    return dict(nome="ABRIS", titolo="ABRIS", tipo="mfd", schermo="ABRIS", aspetto=AB[2] / AB[3],
                schermo_rett=norm(AB, 25, 22, 157, 198), tasti=pannello(AB, t), scritte=scritte, linee=[], viti=viti)


# --- PVI-800: tastiera di navigazione (il suo display non si esporta) ---
PB = (0, 0, 230, 372)


def pvi():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=20, cmd=cmd, **norm(PB, x0, y0, x1, y1), **a))

    colonne = [45, 81, 116, 150, 187]
    righe = [114, 151, 184, 219, 251]
    tasti = [
        [("WPT", "WPT", 11), ("1", "1", 2), ("2", "2", 3), ("3", "3", 4), ("INU_RESET", "INU\nRESET", 12)],
        [("FIX_PNT", "FIX\nPNT", 13), ("4", "4", 5), ("5", "5", 6), ("6", "6", 7), ("INU_PREC", "INU\nPREC", 14)],
        [("AIRFIELD", "AIR\nFIELD", 15), ("7", "7", 8), ("8", "8", 9), ("9", "9", 10), ("INU_NORM", "INU\nNORM", 16)],
        [("NAV_TGT", "NAV\nTGT", 17), ("ENTER", "ENTER", 18), ("0", "0", 1), ("CLEAR", "CLEAR", 19), ("INIT_PNT", "INIT\nPNT", 20)],
        [("SELF_COORD", "SELF\nCOORD", 21), ("DTA_DH", "DTA\nDH", 22), ("WIND", "WIND\nDI/SP", 23),
         ("T_HEAD", "T-HEAD\nTIME/DIS", 24), ("BRG_RA", "BRG/RA\nTGT PNT", 25)],
    ]
    for cy, riga in zip(righe, tasti):
        for cx, (i, et, n) in zip(colonne, riga):
            forma = "tondo" if et.isdigit() else "tasto"
            k(i, et, cx - 16, cy - 14, cx + 16, cy + 14, forma, 3000 + n)
    # selettore dei modi: 7 posizioni (OFF, CHECK, ENT, OPER, STM, K-1, K-2), valori 0 … 0,6
    manopola(k, "MODO", 57, 318, 15, (20, 342, 26), (68, 342, 26), 3026, arg=324, passo=0.1, min=0.0, max=0.6)
    scritte = [dict(testo="WP", **norm(PB, 172, 42, 188, 50)), dict(testo="POI", **norm(PB, 170, 75, 190, 83)),
               dict(testo="OFF CHK ENT OPER STM K1 K2", **norm(PB, 14, 290, 140, 299))]
    viti = [norm(PB, x, y, x, y) for x, y in [(8, 8), (222, 8), (8, 364), (222, 364)]]
    return dict(nome="PVI", titolo="PVI-800", tipo="tastiera", schermo=None, aspetto=PB[2] / PB[3],
                schermo_rett=norm(PB, 38, 18, 158, 76), tasti=pannello(PB, t), scritte=scritte, linee=[], viti=viti)


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 4) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


cartella = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili"
for aereo, titolo in [("Ka-50", "Ka-50 Black Shark 2"), ("Ka-50_3", "Ka-50 Black Shark 3")]:
    p = dict(aereo=aereo, titolo=titolo,
             schermi=[dict(nome="Shkval", w=1000, h=750), dict(nome="ABRIS", w=714, h=952)],
             pannelli=[shkval(), abris(), pvi()])
    out = cartella / f"{aereo}.json"
    out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
    print(out, sum(len(x["tasti"]) for x in p["pannelli"]), "tasti")
