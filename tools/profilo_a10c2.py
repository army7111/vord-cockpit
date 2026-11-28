"""Genera agent/profili/A-10C_2.json: schermi, pannelli e tasti dell'A-10C II.

Posizioni prese dalle texture del cockpit di DCS (dash_front: cornice MFCD; dash_right: pannello e tasti del CDU) e
da una cattura del cockpit (scritte dei rocker), il 22/11. Coordinate in pixel della texture, poi normalizzate (0-1)
dentro il pannello. «dev»/«cmd» da clickabledata.lua (device_commands.Button_n = 3000 + n).

Forme: osb (cappuccio quadrato col quadratino inciso), tasto (quadrato con scritta), tondo (tastierino numerico),
rocker (due metà di uno stesso cappuccio, «gruppo» = scritta in mezzo), manopola (due metà: gira a sinistra/destra;
lo script Lua legge la posizione con «arg» e la sposta di «passo» fra «min» e «max»)."""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


# --- MFCD: cornice nella texture da (60, 25) larga 780 e alta 905 ---
MB = (60, 25, 780, 905)


def mfcd(nome, schermo, dev, titolo):
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=dev, cmd=cmd, **norm(MB, x0, y0, x1, y1), **a))

    centri = [290, 372, 454, 536, 617]
    for i, c in enumerate(centri):                       # OSB 1-5 in alto, da sinistra
        k(f"OSB{i+1}", "", c - 21, 150, c + 21, 191, "osb", 3001 + i)
    for i, c in enumerate([316, 398, 480, 561, 643]):    # OSB 6-10 a destra, dall'alto
        k(f"OSB{i+6}", "", 766, c - 21, 808, c + 21, "osb", 3006 + i)
    for i, c in enumerate(reversed(centri)):            # OSB 11-15 in basso, da destra
        k(f"OSB{i+11}", "", c - 21, 795, c + 21, 837, "osb", 3011 + i)
    for i, c in enumerate([643, 561, 480, 398, 316]):    # OSB 16-20 a sinistra, dal basso
        k(f"OSB{i+16}", "", 101, c - 21, 143, c + 21, "osb", 3016 + i)
    # rocker verticali: metà alta «+», metà bassa «−»; al rilascio il comando di stop
    for g, x0, y0, su, giu, stop in [("ADJ", 100, 175, 21, 22, 23), ("DSP", 765, 175, 24, 25, 26),
                                     ("CON", 100, 697, 30, 31, 32), ("BRT", 765, 697, 27, 28, 29)]:
        k(f"{g}_SU", "+", x0, y0, x0 + 43, y0 + 40, "rocker", 3000 + su, gruppo=g, stop=3000 + stop)
        k(f"{g}_GIU", "−", x0, y0 + 40, x0 + 43, y0 + 80, "rocker", 3000 + giu, gruppo=g, stop=3000 + stop)
    # SYM orizzontale in basso a destra: «−» a sinistra, «+» a destra
    k("SYM_GIU", "−", 678, 795, 719, 837, "rocker", 3034, gruppo="SYM", stop=3035)
    k("SYM_SU", "+", 719, 795, 760, 837, "rocker", 3033, gruppo="SYM", stop=3035)
    # manopola DAY/NT/OFF nell'angolo in basso a sinistra (OFF = 0, NT = 0,1, DAY = 0,2: a destra si accende).
    # Si gira coi due riquadri ◀ ▶ accanto (23/11: toccare le metà del pomello era difficile); «pomo» = dove si
    # disegna il pomello
    pomo = norm(MB, 68, 815, 124, 875)
    for i, et, x0, d in [("MAN_SX", "◀", 132, -1), ("MAN_DX", "▶", 182, 1)]:
        k(i, et, x0, 822, x0 + 46, 868, "manopola", 3036, gruppo="DNO", arg={"MFCD_SX": 325, "MFCD_DX": 351}[nome],
          passo=0.1, min=0.0, max=0.2, dir=d, pomo=pomo)
    scritte = [dict(testo="OFF  NT  DAY", **norm(MB, 132, 874, 228, 892))]
    linee = []
    for c in centri:                                    # tacche bianche dagli OSB verso lo schermo
        linee += [norm(MB, c, 191, c, 210), norm(MB, c, 778, c, 795)]
    for c in [316, 398, 480, 561, 643]:
        linee += [norm(MB, 143, c, 165, c), norm(MB, 744, c, 766, c)]
    viti = [norm(MB, 815, 845, 815, 845), norm(MB, 195, 105, 195, 105), norm(MB, 710, 105, 710, 105)]
    return dict(nome=nome, titolo=titolo, tipo="mfd", schermo=schermo, aspetto=MB[2] / MB[3],
                schermo_rett=norm(MB, 165, 210, 735, 780), tasti=t, scritte=scritte, linee=linee, viti=viti)


# --- CDU: pannello nella texture da (25, 10) largo 630 e alto 860 ---
CB = (25, 10, 630, 860)


def cdu():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, n, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=9, cmd=3000 + n, **norm(CB, x0, y0, x1, y1), **a))

    for j, (r, y) in enumerate(zip(["3", "5", "7", "9"], [177, 220, 264, 308])):
        k(f"LSK{r}L", "→", 90, y - 15, 128, y + 15, "tasto", 1 + j)
        k(f"LSK{r}R", "←", 540, y - 15, 578, y + 15, "tasto", 5 + j)
    for j, (i, et, n) in enumerate([("SYS", "SYS", 9), ("NAV", "NAV", 10), ("WP", "WP", 11), ("OSET", "OSET", 12),
                                    ("FPM", "FPM", 13), ("PREV", "PREV", 14)]):
        x = 90 + j * 65
        k(i, et, x, 398, x + 38, 436, "tasto", n)
    k("BRT_GIU", "DIM", 488, 398, 535, 436, "rocker", 60, gruppo="DIMBRT")
    k("BRT_SU", "BRT", 535, 398, 582, 436, "rocker", 61, gruppo="DIMBRT")
    numeri = {"1": 15, "2": 16, "3": 17, "4": 18, "5": 19, "6": 20, "7": 21, "8": 22, "9": 23}
    for j, c in enumerate("123456789"):
        r, col = divmod(j, 3)
        cx, cy = 70 + col * 70, 477 + r * 63
        k(c, c, cx - 21, cy - 21, cx + 21, cy + 21, "tondo", numeri[c])
    k("PUNTO", "•", 47, 648, 85, 688, "tasto", 25)
    k("0", "0", 119, 647, 161, 689, "tondo", 24)
    k("BARRA", "/", 187, 648, 225, 688, "tasto", 26)
    for j, c in enumerate("ABCDEFGHIJKLMNOPQRSTUVWX"):
        r, col = divmod(j, 6)
        cx, cy = 283 + col * 62, 477 + r * 62
        k(c, c, cx - 19, cy - 19, cx + 19, cy + 19, "tasto", 27 + j)
    for i, et, x, n in [("Y", "Y", 155, 51), ("Z", "Z", 218, 52), ("V1", "", 282, 53), ("V2", "", 345, 54),
                        ("BCK", "BCK", 413, 56), ("SPC", "SPC", 475, 57)]:
        k(i, et, x, 710, x + 40, 750, "tasto", n)
    k("MK", "MK", 185, 770, 225, 810, "tasto", 55)
    k("BL_SX", "◀", 285, 770, 332, 810, "rocker", 64, gruppo="BLANK")
    k("BL_DX", "▶", 332, 770, 380, 810, "rocker", 65, gruppo="BLANK")
    k("CLR", "CLR", 413, 770, 453, 810, "tasto", 58)
    k("FA", "FA", 475, 770, 515, 810, "tasto", 59)
    k("PG_SU", "▲", 87, 715, 127, 761, "rocker", 62, gruppo="P G")
    k("PG_GIU", "▼", 87, 761, 127, 808, "rocker", 63, gruppo="P G")
    k("PIU", "+", 543, 715, 583, 761, "rocker", 66, gruppo="±")
    k("MENO", "−", 543, 761, 583, 808, "rocker", 67, gruppo="±")
    viti = [norm(CB, x, y, x, y) for x, y in [(150, 65), (510, 65), (115, 355), (545, 355), (55, 845), (625, 845)]]
    return dict(nome="CDU", titolo="CDU", tipo="tastiera", schermo=None, aspetto=CB[2] / CB[3],
                schermo_rett=norm(CB, 150, 95, 510, 365), tasti=t, scritte=[], linee=[], viti=viti)


p = dict(aereo="A-10C_2", titolo="A-10C II Tank Killer",
         schermi=[dict(nome="LEFT_MFCD", w=950, h=950), dict(nome="RIGHT_MFCD", w=950, h=950)],
         pannelli=[mfcd("MFCD_SX", "LEFT_MFCD", 2, "MFD sx"), mfcd("MFCD_DX", "RIGHT_MFCD", 3, "MFD dx"), cdu()])


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 4) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


out = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili" / "A-10C_2.json"
out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
print(out, sum(len(x["tasti"]) for x in p["pannelli"]), "tasti")
