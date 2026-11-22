"""Genera agent/profili/A-10C_2.json: schermi, pannelli e tasti dell'A-10C II.

Coordinate dei tasti normalizzate (0-1) dentro il pannello; «dev»/«cmd» sono device e comando di DCS
(clickabledata.lua: device_commands.Button_n = 3000 + n), per lo script Lua di P3.
Posizioni dei rocker e della manopola DAY/NT/OFF approssimate: da verificare guardando il cockpit."""
import json, pathlib

def mfcd(nome, schermo, dev, titolo):
    t = []
    s0, s1 = 0.15, 0.85          # lo schermo dentro la cornice
    passo = (s1 - s0) / 5
    lato = 0.085
    for i in range(5):           # OSB 1-5 in alto da sinistra
        c = s0 + passo * (i + 0.5)
        t.append(dict(id=f"OSB{i+1}", et="", x=c - lato/2, y=0.02, w=lato, h=lato, dev=dev, cmd=3001 + i))
    for i in range(5):           # OSB 6-10 a destra dall'alto
        c = s0 + passo * (i + 0.5)
        t.append(dict(id=f"OSB{i+6}", et="", x=0.98 - lato, y=c - lato/2, w=lato, h=lato, dev=dev, cmd=3006 + i))
    for i in range(5):           # OSB 11-15 in basso da destra
        c = s1 - passo * (i + 0.5)
        t.append(dict(id=f"OSB{i+11}", et="", x=c - lato/2, y=0.98 - lato, w=lato, h=lato, dev=dev, cmd=3011 + i))
    for i in range(5):           # OSB 16-20 a sinistra dal basso
        c = s1 - passo * (i + 0.5)
        t.append(dict(id=f"OSB{i+16}", et="", x=0.02, y=c - lato/2, w=lato, h=lato, dev=dev, cmd=3016 + i))
    # rocker negli angoli: metà su e metà giù (comando di stop al rilascio)
    rocker = [("ADJ", 0.01, 0.01, 21, 22, 23), ("DSP", 0.87, 0.01, 24, 25, 26),
              ("SYM", 0.01, 0.87, 33, 34, 35), ("CON", 0.87, 0.87, 30, 31, 32)]
    for n, x, y, su, giu, stop in rocker:
        t.append(dict(id=f"{n}_SU", et=f"{n} ▲", x=x, y=y, w=0.12, h=0.06, dev=dev, cmd=3000 + su, stop=3000 + stop))
        t.append(dict(id=f"{n}_GIU", et="▼", x=x, y=y + 0.06, w=0.12, h=0.06, dev=dev, cmd=3000 + giu, stop=3000 + stop))
    # BRT e la manopola DAY/NT/OFF non ci stanno negli angoli: per ora restano fuori (si usano poco in volo)
    return dict(nome=nome, titolo=titolo, tipo="mfd", schermo=schermo, aspetto=1.0,
                schermo_rett=dict(x=s0, y=s0, w=s1 - s0, h=s1 - s0), tasti=t)

def cdu():
    t = []
    def k(i, et, x, y, w, h, n, **a):
        t.append(dict(id=i, et=et, x=x, y=y, w=w, h=h, dev=9, cmd=3000 + n, **a))
    # LSK ai lati della finestra dello schermo (che qui resta vuota)
    for j, r in enumerate(["3", "5", "7", "9"]):
        y = 0.07 + j * 0.075
        k(f"LSK{r}L", "◀", 0.02, y, 0.08, 0.06, 1 + j)
        k(f"LSK{r}R", "▶", 0.90, y, 0.08, 0.06, 5 + j)
    # fila dei tasti funzione
    for j, (i, et, n) in enumerate([("SYS", "SYS", 9), ("NAV", "NAV", 10), ("WP", "WP\nMENU", 11), ("OSET", "OSET", 12),
                                    ("FPM", "FPM", 13), ("PREV", "PREV", 14)]):
        k(i, et, 0.04 + j * 0.155, 0.40, 0.14, 0.055, n)
    # tastiera alfabetica a sinistra (6 colonne), numerica a destra (3 colonne)
    lettere = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    for j, c in enumerate(lettere):
        r, col = divmod(j, 6)
        k(c, c, 0.02 + col * 0.095, 0.48 + r * 0.075, 0.085, 0.065, 27 + j)
    numeri = ["1", "2", "3", "4", "5", "6", "7", "8", "9", ".", "0", "/"]
    cmdn = {"1": 15, "2": 16, "3": 17, "4": 18, "5": 19, "6": 20, "7": 21, "8": 22, "9": 23, "0": 24, ".": 25, "/": 26}
    for j, c in enumerate(numeri):
        r, col = divmod(j, 3)
        k({".": "PUNTO", "/": "BARRA"}.get(c, c), c, 0.62 + col * 0.12, 0.48 + r * 0.075, 0.11, 0.065, cmdn[c])
    # altri tasti
    k("MK", "MK", 0.02 + 2 * 0.095, 0.48 + 4 * 0.075, 0.085, 0.065, 55)
    k("BCK", "BCK", 0.02 + 3 * 0.095, 0.48 + 4 * 0.075, 0.085, 0.065, 56)
    k("SPC", "SPC", 0.02 + 4 * 0.095, 0.48 + 4 * 0.075, 0.085, 0.065, 57)
    k("CLR", "CLR", 0.02 + 5 * 0.095, 0.48 + 4 * 0.075, 0.085, 0.065, 58)
    k("FA", "FA", 0.62, 0.48 + 4 * 0.075, 0.11, 0.065, 59)
    k("PIU", "+", 0.74, 0.48 + 4 * 0.075, 0.11, 0.065, 66)
    k("MENO", "−", 0.86, 0.48 + 4 * 0.075, 0.11, 0.065, 67)
    k("PG_SU", "PG ▲", 0.62, 0.48 + 5 * 0.075, 0.17, 0.065, 62)
    k("PG_GIU", "PG ▼", 0.80, 0.48 + 5 * 0.075, 0.17, 0.065, 63)
    k("BL_SX", "◀ ▢", 0.02, 0.48 + 5 * 0.075, 0.18, 0.065, 64)
    k("BL_DX", "▢ ▶", 0.21, 0.48 + 5 * 0.075, 0.18, 0.065, 65)
    k("BRT_GIU", "DIM", 0.40, 0.48 + 5 * 0.075, 0.09, 0.065, 60)
    k("BRT_SU", "BRT", 0.495, 0.48 + 5 * 0.075, 0.09, 0.065, 61)
    return dict(nome="CDU", titolo="CDU", tipo="tastiera", schermo=None, aspetto=0.82,
                schermo_rett=dict(x=0.12, y=0.04, w=0.76, h=0.33), tasti=t)

p = dict(aereo="A-10C_2", titolo="A-10C II Tank Killer",
         schermi=[dict(nome="LEFT_MFCD", w=950, h=950), dict(nome="RIGHT_MFCD", w=950, h=950)],
         pannelli=[mfcd("MFCD_SX", "LEFT_MFCD", 2, "MFD sx"), mfcd("MFCD_DX", "RIGHT_MFCD", 3, "MFD dx"), cdu()])
for pa in p["pannelli"]:
    for k in pa["tasti"]:
        for c in ("x", "y", "w", "h"):
            k[c] = round(k[c], 4)
out = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili" / "A-10C_2.json"
out.write_text(json.dumps(p, ensure_ascii=False, indent=1) + "\n")
print(out, sum(len(x["tasti"]) for x in p["pannelli"]), "tasti")
