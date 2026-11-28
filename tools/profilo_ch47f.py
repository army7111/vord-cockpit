"""Genera agent/profili/CH-47Fbl1.json: posto del pilota del CH-47F (seduto a DESTRA).

Schermi esportati da DCS (Mods/aircraft/GCBase/Cockpit/Scripts, BAKE/init*.lua), il 23/11:
  MFD pilota esterno «MFCD_PILOT_OUT», interno «MFCD_PILOT_IN», centrale «CENTER_MFCD», CDU destra «RIGHT_CDU».
  Gli MFD laterali cercano PRIMA «LEFT_MFCD»/«RIGHT_MFCD» (come l'A-10C, due MFD per nome): per questo l'agent
  scrive nel MonitorSetup gli schermi di un aereo solo.
MFD 3:4 verticali (page.lua: 1024/768), CDU quadrata. In fila devono stare nei 1910 px del monitor virtuale.
Comandi da CH-47F/Cockpit/Scripts/clickabledata.lua e devices.lua (CDU_RIGHT = 3, MFD_CENTER = 7,
MFD_PILOT_INBOARD = 8, MFD_PILOT_OUTBOARD = 9; Button_n = 3000 + n).
Posizioni dalle figure del manuale (DCS CH-47F Early Access Guide EN: p. 62 MFD 624x761, p. 68 CDU 660x992).
"""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


def pannello(box, t):
    for x in t:
        if "pomo_px" in x:
            x["pomo"] = norm(box, *x.pop("pomo_px"))
    return t


# --- MFD: figura 624 x 761, schermo (86, 80)-(537, 682) ---
MB = (0, 0, 624, 761)


def mfd(nome, titolo, schermo, dev, arg_pwr):
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=dev, cmd=cmd, **norm(MB, x0, y0, x1, y1), **a))

    oriz = [128, 188, 248, 312, 376, 435, 495]          # centri di T1-T7 e B1-B7, da sinistra
    vert = [145, 205, 265, 325, 386, 443, 503, 562, 621]  # centri di L1-L9 e R1-R9, dall'alto
    for i, c in enumerate(oriz):
        k(f"T{i+1}", "", c - 15, 18, c + 15, 44, "osb", 3001 + i)
        k(f"B{i+1}", "", c - 15, 719, c + 15, 745, "osb", 3017 + i)
    for i, c in enumerate(vert):
        k(f"R{i+1}", "", 580, c - 15, 607, c + 15, "osb", 3008 + i)
        k(f"L{i+1}", "", 17, c - 15, 44, c + 15, "osb", 3024 + i)
    # rocker verticali: metà alta su, metà bassa giù, al rilascio lo stop
    for g, x0, y0, su, giu, stop in [("VID BRT", 576, 54, 34, 35, 36), ("BK LT", 19, 659, 40, 41, 42),
                                     ("VID CON", 575, 659, 37, 38, 39)]:
        k(f"{g}_SU", "▲", x0, y0, x0 + 31, y0 + 24, "rocker", 3000 + su, gruppo=g, stop=3000 + stop)
        k(f"{g}_GIU", "▼", x0, y0 + 24, x0 + 31, y0 + 48, "rocker", 3000 + giu, gruppo=g, stop=3000 + stop)
    # accensione OFF / NVG / NORM (0 / 0,5 / 1) nell'angolo in alto a sinistra, coi riquadri sotto
    for i, et, x0, d in [("PWR_SX", "◀", 4, -1), ("PWR_DX", "▶", 40, 1)]:
        k(i, et, x0, 82, x0 + 32, 114, "manopola", 3033, gruppo="PWR", arg=arg_pwr, passo=0.5, min=0.0, max=1.0,
          dir=d, pomo_px=(11, 36, 50, 75))
    scritte = [dict(testo="OFF NVG NORM", **norm(MB, 50, 4, 110, 16))]
    linee = []
    for c in oriz:
        linee += [norm(MB, c, 44, c, 76), norm(MB, c, 686, c, 719)]
    for c in vert:
        linee += [norm(MB, 44, c, 84, c), norm(MB, 540, c, 580, c)]
    viti = [norm(MB, x, y, x, y) for x, y in [(22, 18), (600, 18), (22, 740), (600, 740)]]
    return dict(nome=nome, titolo=titolo, tipo="mfd", schermo=schermo, aspetto=MB[2] / MB[3],
                schermo_rett=norm(MB, 86, 80, 537, 682), tasti=pannello(MB, t), scritte=scritte, linee=linee, viti=viti)


# (da sinistra come in cabina: centrale, interno, esterno; la CDU del pilota è sulla console in mezzo)


# --- CDU destra: figura 660 x 992, schermo (114, 66)-(530, 474) ---
CB = (0, 0, 660, 992)


def cdu():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, n, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=3, cmd=3000 + n, **norm(CB, x0, y0, x1, y1), **a))

    def tasto(i, et, cx, cy, n, w=50, h=34, forma="tasto"):
        k(i, et, cx - w / 2, cy - h / 2, cx + w / 2, cy + h / 2, forma, n)

    for i, (nome, et, n) in enumerate([("MSN", "MSN", 70), ("FPLN", "FPLN", 71), ("FD", "FD", 72), ("IDX", "IDX", 64),
                                       ("DIR", "DIR", 73), ("SNSR", "SNSR", 74), ("MFD_DATA", "MFD\nDATA", 75)]):
        tasto(nome, et, 87 + i * 80, 30, n, w=56, h=36)
    for j, cy in enumerate([152, 199, 247, 296, 344, 392]):
        tasto(f"LSK_L{j+1}", "→", 47, cy, 50 + j, h=28)
        tasto(f"LSK_R{j+1}", "←", 608, cy, 56 + j, h=28)
    tasto("BRT", "BRT", 43, 464, 62, h=30)
    tasto("DIM", "DIM", 43, 513, 63, h=30)
    for i, (nome, et, n) in enumerate([("CNI", "CNI", 76), ("PAD", "PAD", 77), ("SX", "←", 4), ("DX", "→", 5),
                                       ("SU", "↑", 6), ("GIU", "↓", 7), ("CLR", "CLR", 8), ("WPN", "WPN", 78)]):
        tasto(nome, et, 110 + i * 72.7, 510, n, w=52)
    righe = ["123ABCDEFG", "456HIJKLMN", "789OPQRSTU"]
    cifre = {"0": 10, **{str(d): 10 + d for d in range(1, 10)}}
    for r, riga in enumerate(righe):
        for c, ch in enumerate(riga):
            n = cifre[ch] if ch.isdigit() else 23 + ord(ch) - ord("A")
            tasto(ch, ch, 38 + c * 64.8, 566 + r * 56.7, n, w=52, h=44)
    for c, (nome, et, n) in enumerate([("0", "0", 10), ("PUNTO", "•", 20), ("V", "V", 44), ("W", "W", 45),
                                       ("X", "X", 46), ("Y", "Y", 47), ("Z", "Z", 48), ("SP", "SP", 9)], start=1):
        tasto(nome, et, 38 + c * 64.8, 736, n, w=52, h=44)
    for i, (nome, et, n) in enumerate([("MARK", "MARK", 65), ("BARRA", "/", 21), ("TRATTINO", "–", 22),
                                       ("TDL", "TDL", 79), ("ASE", "ASE", 80), ("VUOTO", "", 66),
                                       ("DATA", "DATA", 81), ("STAT", "STAT", 82)]):
        tasto(nome, et, 87 + i * 69.1, 789, n, w=54, h=36)
    # manopola doppia: interna (si gira e si preme, toccando il pomello) e anello esterno
    # (l'anello esterno si disegna prima, più grande, e il pomello interno sopra)
    for i, et, x0, d in [("EST_SX", "◀◀", 40, -1), ("EST_DX", "▶▶", 570, 1)]:
        k(i, et, x0, 880, x0 + 50, 930, "manopola", 2, gruppo="EST", passo=0.1, dir=d, pomo_px=(280, 845, 400, 965))
    pomo = (302, 867, 378, 943)
    for i, et, x0, d in [("INT_SX", "−", 170, -1), ("INT_DX", "+", 440, 1)]:
        k(i, et, x0, 880, x0 + 50, 930, "manopola", 1, gruppo="INT", passo=0.1, dir=d, pomo_px=pomo)
    k("INT_PREMI", "", 305, 870, 375, 940, "pomo", 3, gruppo="INT")
    viti = [norm(CB, x, y, x, y) for x, y in [(20, 20), (640, 20), (20, 970), (640, 970)]]
    return dict(nome="CDU", titolo="CDU", tipo="mfd", schermo="RIGHT_CDU", aspetto=CB[2] / CB[3],
                schermo_rett=norm(CB, 114, 66, 530, 474), tasti=pannello(CB, t), scritte=[], linee=[], viti=viti)


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 4) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


cartella = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili"
for aereo in ["CH-47Fbl1"]:  # nome in DCS (LoGetSelfData().Name, visto nel log il 23/11)
    p = dict(aereo=aereo, titolo="CH-47F Chinook",
             schermi=[dict(nome="CENTER_MFCD", w=466, h=622), dict(nome="MFCD_PILOT_IN", w=466, h=622),
                      dict(nome="MFCD_PILOT_OUT", w=466, h=622), dict(nome="RIGHT_CDU", w=480, h=480)],
             pannelli=[mfd("MFD_CENTRO", "MFD centrale", "CENTER_MFCD", 7, 866),
                       mfd("MFD_INT", "MFD interno", "MFCD_PILOT_IN", 8, 902),
                       mfd("MFD_EST", "MFD esterno", "MFCD_PILOT_OUT", 9, 938), cdu()])
    out = cartella / f"{aereo}.json"
    out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
    print(out, sum(len(x["tasti"]) for x in p["pannelli"]), "tasti")
