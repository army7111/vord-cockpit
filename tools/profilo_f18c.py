"""Genera agent/profili/FA-18C_hornet.json: F/A-18C Hornet (nome di LoGetSelfData().Name = type in Mods/aircraft/FA-18C/entry.lua).

Schermi (viewport del mod, FA-18C_viewport): LEFT_MFCD e RIGHT_MFCD (DDI), CENTER_MFCD (AMPCD), quadrati 630x630 in fila
(3*630 + 2*10 = 1910). Comandi da FA-18C clickabledata/command_defs/devices (Button_n = 3000 + n; i contatori di
command_defs partono da start_command + 1). Device: UFC 25, MDI_LEFT 35, MDI_RIGHT 36, AMPCD 37.
  DDI: off/night/day 3001 (arg 51/76), brightness 3002 (arg 52/77), contrast 3003 (arg 53/78), PB1-20 = 3011-3030
       (in senso orario dal tasto più basso a sinistra: sinistra dal basso, alto da sinistra, destra dall'alto, sotto da destra).
  AMPCD: brightness/off 3001 (arg 203), DAY 3002, NGT 3003, SYM su/giù 3004/3005, CONT 3006/3007, GAIN 3008/3009, PB1-20 = 3011-3030.
  UFC: A/P IFF TCN ILS D/L BCN ON/OFF 3001-3007, pull COMM1/2 3008/3009, OSB1-5 3010-3014, I/P 3015, EMCON 3017,
       tasto 0 = 3018, 1-9 = 3019-3027, CLR 3028, ENT 3029, volume COMM1/COMM2/BRT 3030/3031/3032 (arg 108/123/109),
       canale COMM1/COMM2 3033/3034 (relativo, passo 0,2).
Posizioni: disegno proporzionato sulla foto del cockpit (le texture non servono)."""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


def cornice(box, t):
    for x in t:
        if "pomo_px" in x:
            x["pomo"] = norm(box, *x.pop("pomo_px"))
    return t


# --- DDI / AMPCD: cornice 700 x 800, schermo quadrato (110, 120)-(590, 600) ---
MB = (0, 0, 700, 800)
SCH = (110, 120, 590, 600)
DY = 70  # DDI: striscia in alto per night/day, tutto il resto scende
PASSO = 96
C0 = 158  # centro del primo tasto (poi +96 x 5)


def manopola_riquadri(k, gruppo, dev, cmd, cx, arg, passo, mn, mx, e_sx="◀", e_dx="▶", cy=728):
    """pomello (cerchio di 56 px) in basso con i due riquadri ai lati; arg = 0: relativa"""
    for i, et, x0, d in [(f"{gruppo}_SX", e_sx, cx - 88, -1), (f"{gruppo}_DX", e_dx, cx + 40, 1)]:
        extra = dict(arg=arg, min=mn, max=mx) if arg else {}
        k(i, et, x0, cy - 24, x0 + 48, cy + 24, "manopola", cmd, gruppo=gruppo, passo=passo, dir=d,
          pomo_px=(cx - 28, cy - 28, cx + 28, cy + 28), **extra)


def schermo_pannello(nome, schermo, dev, titolo, ampcd):
    t = []
    dy = 0 if ampcd else DY
    MB = (0, 0, 700, 800 + dy)

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        if "pomo_px" in a:
            p = a["pomo_px"]
            a["pomo_px"] = (p[0], p[1] + dy, p[2], p[3] + dy)
        t.append(dict(id=i, et=et, forma=forma, dev=dev, cmd=cmd, **norm(MB, x0, y0 + dy, x1, y1 + dy), **a))

    def sc(testo, x0, y0, x1, y1):
        return dict(testo=testo, **norm(MB, x0, y0 + dy, x1, y1 + dy))

    def pb(i, cx, cy):
        k(f"PB{i}", "", cx - 22, cy - 22, cx + 22, cy + 22, "osb", 3010 + i)

    for i in range(5):
        pb(1 + i, 60, C0 + (4 - i) * PASSO + 10)          # sinistra, dal basso
        pb(6 + i, C0 + i * PASSO, 70)                      # alto, da sinistra
        pb(11 + i, 640, C0 + i * PASSO + 10)               # destra, dall'alto
        pb(16 + i, C0 + (4 - i) * PASSO, 650)              # basso, da destra
    scritte = []
    if not ampcd:
        arg = {"LEFT_MFCD": (51, 52, 53), "RIGHT_MFCD": (76, 77, 78)}[schermo]
        # night/day in alto a sinistra, BRT in basso a sinistra, CONT in basso a destra (come nel cockpit)
        manopola_riquadri(k, "NDO", dev, 3001, 120, arg[0], 0.1, 0.0, 0.2, cy=-36)
        manopola_riquadri(k, "BRT", dev, 3002, 120, arg[1], 0.1, 0.0, 1.0, "−", "+", cy=728)
        manopola_riquadri(k, "CONT", dev, 3003, 580, arg[2], 0.1, 0.0, 1.0, "−", "+", cy=728)
        scritte = [sc("OFF NT DAY", 215, -46, 315, -26), sc("BRT", 90, 762, 150, 782), sc("CONT", 550, 762, 610, 782)]
    else:
        # GAIN (alto a sinistra) e SYM (alto a destra): rocker orizzontali − / +
        for g, x0, giu, su in [("GAIN", 14, 3009, 3008), ("SYM", 604, 3005, 3004)]:
            k(f"{g}_GIU", "−", x0, 20, x0 + 42, 62, "rocker", giu, gruppo=g, val=-1)
            k(f"{g}_SU", "+", x0 + 42, 20, x0 + 84, 62, "rocker", su, gruppo=g)
            scritte.append(dict(testo=g, **norm(MB, x0 + 10, 64, x0 + 74, 82)))
        # in basso: OFF/BRT (manopola 0-1), NGT/DAY, CONT
        manopola_riquadri(k, "BRT", dev, 3001, 120, 203, 0.1, 0.0, 1.0, "−", "+")
        k("NGT", "NGT", 292, 712, 346, 752, "rocker", 3003, gruppo="N/D", val=-1)
        k("DAY", "DAY", 346, 712, 400, 752, "rocker", 3002, gruppo="N/D")
        k("CONT_GIU", "−", 538, 712, 580, 752, "rocker", 3007, gruppo="CONT", val=-1)
        k("CONT_SU", "+", 580, 712, 622, 752, "rocker", 3006, gruppo="CONT")
        scritte += [dict(testo="OFF BRT", **norm(MB, 70, 762, 170, 782)), dict(testo="NGT/DAY", **norm(MB, 292, 762, 400, 782)),
                    dict(testo="CONT", **norm(MB, 550, 762, 610, 782))]
    linee = []
    for i in range(5):
        c = C0 + i * PASSO
        linee += [norm(MB, c, 92 + dy, c, 120 + dy), norm(MB, c, 600 + dy, c, 628 + dy)]
        cy = c + 10 + dy
        linee += [norm(MB, 82, cy, 110, cy), norm(MB, 590, cy, 618, cy)]
    viti = [norm(MB, x, y + dy, x, y + dy) for x, y in [(20, 100), (680, 100), (20, 690), (680, 690)]]
    return dict(nome=nome, titolo=titolo, tipo="mfd", schermo=schermo, aspetto=MB[2] / MB[3],
                schermo_rett=norm(MB, SCH[0], SCH[1] + dy, SCH[2], SCH[3] + dy), tasti=cornice(MB, t), scritte=scritte, linee=linee, viti=viti)


# --- UFC: cornice 700 x 820, senza schermo ---
UB = (0, 0, 700, 820)


def ufc():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=25, cmd=cmd, **norm(UB, x0, y0, x1, y1), **a))

    def tasto(i, et, cx, cy, n, w=70, h=48, forma="tasto"):
        k(i, et, cx - w / 2, cy - h / 2, cx + w / 2, cy + h / 2, forma, 3000 + n)

    for i, (nome, n) in enumerate([("A/P", 1), ("IFF", 2), ("TCN", 3), ("ILS", 4), ("D/L", 5), ("BCN", 6), ("ON/OFF", 7)]):
        tasto(nome, nome, 70 + i * 93, 50, n, w=76)
    # 5 option select in colonna (gli schermi sono altrove: restano i soli pulsanti)
    for i in range(5):
        tasto(f"OS{i+1}", f"{i+1}", 590, 160 + i * 50, 10 + i, w=64, h=42, forma="osb")
    tasto("IP", "I/P", 70, 160, 15)
    tasto("EMCON", "EMCON", 70, 230, 17, w=84)
    # tastiera: 1-9, CLR 0 ENT
    k_n = {"0": 18, **{str(d): 18 + d for d in range(1, 10)}}
    for j, c in enumerate("123456789"):
        r, col = divmod(j, 3)
        tasto(c, c, 250 + col * 100, 160 + r * 74, k_n[c], w=76, h=58, forma="tondo")
    tasto("CLR", "CLR", 250, 160 + 3 * 74, 28, w=76, h=58)
    tasto("0", "0", 350, 160 + 3 * 74, 18, w=76, h=58, forma="tondo")
    tasto("ENT", "ENT", 450, 160 + 3 * 74, 29, w=76, h=58)
    # COMM1 a sinistra, COMM2 a destra: volume (assoluto, arg) e canale (relativo) col pull sul pomello
    scritte = []
    for n, cx, vol, arg, ch, pull in [(1, 125, 3030, 108, 3033, 3008), (2, 575, 3031, 123, 3034, 3009)]:
        for g, cy, cmd, a, p in [(f"VOL{n}", 440, vol, arg, 0.1), (f"CH{n}", 550, ch, 0, 0.2)]:
            for i, et, x0, d in [(f"{g}_SX", "◀", cx - 88, -1), (f"{g}_DX", "▶", cx + 40, 1)]:
                extra = dict(arg=a, min=0.0, max=1.0) if a else {}
                k(i, et, x0, cy - 24, x0 + 48, cy + 24, "manopola", cmd, gruppo=g, passo=p, dir=d,
                  pomo_px=(cx - 28, cy - 28, cx + 28, cy + 28), **extra)
        k(f"PULL{n}", "", cx - 28, 550 - 28, cx + 28, 550 + 28, "pomo", pull, gruppo=f"CH{n}")
        scritte += [dict(testo=f"COMM {n} VOL", **norm(UB, cx - 70, 470, cx + 70, 490)),
                    dict(testo=f"COMM {n} CH (premi = PULL)", **norm(UB, cx - 90, 586, cx + 90, 606))]
    # BRT in basso al centro
    for i, et, x0, d in [("BRT_SX", "−", 262, -1), ("BRT_DX", "+", 390, 1)]:
        k(i, et, x0, 700, x0 + 48, 748, "manopola", 3032, gruppo="BRT", passo=0.1, dir=d, arg=109, min=0.0, max=1.0,
          pomo_px=(322, 696, 378, 752))
    scritte.append(dict(testo="BRT", **norm(UB, 320, 760, 380, 780)))
    viti = [norm(UB, x, y, x, y) for x, y in [(18, 18), (682, 18), (18, 802), (682, 802)]]
    return dict(nome="UFC", titolo="UFC", tipo="tastiera", schermo=None, aspetto=UB[2] / UB[3],
                schermo_rett=norm(UB, 130, 100, 560, 140), tasti=cornice(UB, t), scritte=scritte, linee=[], viti=viti)


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 4) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


aereo = "FA-18C_hornet"
p = dict(aereo=aereo, titolo="F/A-18C Hornet",
         schermi=[dict(nome="LEFT_MFCD", w=630, h=630), dict(nome="CENTER_MFCD", w=630, h=630),
                  dict(nome="RIGHT_MFCD", w=630, h=630)],
         pannelli=[schermo_pannello("DDI_SX", "LEFT_MFCD", 35, "DDI sx", False),
                   schermo_pannello("AMPCD", "CENTER_MFCD", 37, "AMPCD", True),
                   schermo_pannello("DDI_DX", "RIGHT_MFCD", 36, "DDI dx", False), ufc()])
out = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili" / f"{aereo}.json"
out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
print(out, [(x["nome"], len(x["tasti"])) for x in p["pannelli"]])
