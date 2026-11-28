"""Genera agent/profili/F-16C_50.json: i due MFD e la tastiera ICP dell'F-16C Viper (bl.50).

Numeri da clickabledata/command_defs di DCS: UFC (ICP) = device 17, MFD sinistro 24, destro 25; comando = 3000 + posizione
nel contatore (OSB 1-20 = 3001-3020, GAIN su/giù 3021/3022, SYM 3023/3024, CON 3025/3026, BRT 3027/3028).
Posizioni: disegno pulito e proporzionato (proporzioni dalla foto del cockpit), non da texture. Coordinate in pixel del
pannello, poi normalizzate (0-1).

OSB: 1-5 in alto da sinistra, 6-10 a destra dall'alto, 11-15 in basso da destra, 16-20 a sinistra dal basso.
I rocker rilasciati mandano lo stesso comando con 0 (Rocker_switch_*: stop_action = lo stesso comando).
RTN, DN e WARN RESET mandano -1 alla pressione (campo «val»), poi 0 al rilascio."""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


MB = (0, 0, 820, 830)
SCH = (150, 200, 670, 720)       # schermo quadrato 520 x 520


def mfd(nome, schermo, dev, titolo):
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=dev, cmd=cmd, **norm(MB, x0, y0, x1, y1), **a))

    passo = (SCH[2] - SCH[0]) / 5
    cs = [SCH[0] + passo * (i + 0.5) for i in range(5)]          # centri lungo l'asse x
    cy = [SCH[1] + passo * (i + 0.5) for i in range(5)]          # centri lungo l'asse y
    for i, c in enumerate(cs):                                   # 1-5 in alto
        k(f"OSB{i+1}", "", c - 24, 120, c + 24, 162, "osb", 3001 + i)
    for i, c in enumerate(cy):                                   # 6-10 a destra
        k(f"OSB{i+6}", "", 708, c - 24, 750, c + 24, "osb", 3006 + i)
    for i, c in enumerate(reversed(cs)):                         # 11-15 in basso da destra
        k(f"OSB{i+11}", "", c - 24, 758, c + 24, 800, "osb", 3011 + i)
    for i, c in enumerate(reversed(cy)):                         # 16-20 a sinistra dal basso
        k(f"OSB{i+16}", "", 70, c - 24, 112, c + 24, "osb", 3016 + i)
    # rocker verticali (metà alta «+», bassa «−») negli angoli
    for g, x0, y0, su, giu in [("GAIN", 70, 100, 21, 22), ("SYM", 708, 100, 23, 24),
                               ("CON", 70, 740, 25, 26), ("BRT", 708, 740, 27, 28)]:
        k(f"{g}_SU", "+", x0, y0, x0 + 42, y0 + 40, "rocker", 3000 + su, gruppo=g)
        k(f"{g}_GIU", "−", x0, y0 + 40, x0 + 42, y0 + 80, "rocker", 3000 + giu, gruppo=g)
    scritte = [dict(testo=g, **norm(MB, x0, y0, x0 + 42, y0 + 14))
               for g, x0, y0 in [("GAIN", 70, 82), ("SYM", 708, 82), ("CON", 70, 822), ("BRT", 708, 822)]]
    linee = []
    for c in cs:
        linee += [norm(MB, c, 162, c, 180), norm(MB, c, 740, c, 758)]
    for c in cy:
        linee += [norm(MB, 112, c, 130, c), norm(MB, 690, c, 708, c)]
    return dict(nome=nome, titolo=titolo, tipo="mfd", schermo=schermo, aspetto=MB[2] / MB[3],
                schermo_rett=norm(MB, *SCH), tasti=t, scritte=scritte, linee=linee, viti=[])


IB = (0, 0, 470, 430)


def icp():
    t = []

    def k(i, et, x0, y0, x1, y1, forma, cmd, **a):
        t.append(dict(id=i, et=et, forma=forma, dev=17, cmd=cmd, **norm(IB, x0, y0, x1, y1), **a))

    # fila alta: sei tasti tondi
    for j, (i, et, c) in enumerate([("COM1", "COM1", 3012), ("COM2", "COM2", 3013), ("IFF", "IFF", 3014),
                                    ("LIST", "LIST", 3015), ("AA", "A-A", 3018), ("AG", "A-G", 3019)]):
        cx = 108 + j * 52.8
        k(i, et, cx - 22, 22, cx + 22, 66, "tondo", c)
    # tastierino: 3 colonne di cifre + colonna RCL / ENTR / 0
    cifre = [("1", "1 T-ILS", 3003), ("2", "2 ALOW", 3004), ("3", "3", 3005),
             ("4", "4 STPT", 3006), ("5", "5 CRUS", 3007), ("6", "6 TIME", 3008),
             ("7", "7 MARK", 3009), ("8", "8 FIX", 3010), ("9", "9 A-CAL", 3011)]
    for j, (i, et, c) in enumerate(cifre):
        r, col = divmod(j, 3)
        cx, cy = 117 + col * 66, 112 + r * 62
        k(i, et, cx - 28, cy - 26, cx + 28, cy + 26, "tasto", c)
    k("RCL", "RCL", 289, 86, 345, 138, "tasto", 3017)
    k("ENTR", "ENTR", 289, 148, 345, 200, "tasto", 3016)
    k("0", "0 M-SEL", 289, 210, 345, 262, "tasto", 3002)
    # manopole HUD a sinistra (SYM, BRT raster) e a destra (RET DEPR, CONT): riquadri ◀ ▶ + pomello
    for g, x0, y0, c, arg, pomo_px in [("SYM", 14, 90, 3022, 190, (22, 90, 62, 130)),
                                       ("BRT", 14, 220, 3023, 191, (22, 220, 62, 260)),
                                       ("RET", 410, 90, 3020, 192, (418, 90, 458, 130)),
                                       ("CONT", 410, 220, 3021, 193, (418, 220, 458, 260))]:
        pomo = norm(IB, *pomo_px)
        for s, et, d, dy in [("SX", "◀", -1, 44), ("DX", "▶", 1, 44 + 36)]:
            k(f"{g}_{s}", et, x0, y0 + dy, x0 + 46, y0 + dy + 32, "manopola", c, gruppo=g, arg=arg,
              passo=0.1, min=0.0, max=1.0, dir=d, pomo=pomo)
    # in basso a sinistra: DRIFT C/O (+1) e WARN RESET (-1)
    k("DRIFT", "DRIFT C/O", 20, 316, 100, 354, "tasto", 3028)
    k("WARN", "WARN RESET", 20, 364, 100, 402, "tasto", 3029, val=-1)
    # DCS: croce a quattro vie (RTN sinistra, SEQ destra, UP sopra, DN sotto)
    k("DCS_UP", "UP", 205, 310, 265, 346, "tasto", 3034)
    k("DCS_DN", "DN", 205, 386, 265, 422, "tasto", 3035, val=-1)
    k("DCS_RTN", "RTN", 135, 348, 200, 384, "tasto", 3032, val=-1)
    k("DCS_SEQ", "SEQ", 270, 348, 335, 384, "tasto", 3033)
    # a destra in basso: DED (+/−), FLIR (+/−) e Wx
    k("DED_SU", "▲", 350, 310, 390, 346, "rocker", 3030, gruppo="DED")
    k("DED_GIU", "▼", 350, 346, 390, 382, "rocker", 3031, gruppo="DED")
    k("FLIR_SU", "+", 410, 310, 450, 346, "rocker", 3025, gruppo="FLIR")
    k("FLIR_GIU", "−", 410, 346, 450, 382, "rocker", 3026, gruppo="FLIR")
    k("WX", "Wx", 350, 392, 450, 422, "tasto", 3024)
    scritte = [dict(testo=s, **norm(IB, *b)) for s, b in [("SYM", (14, 70, 60, 86)), ("BRT", (14, 200, 60, 216)),
               ("RET DEPR", (400, 70, 466, 86)), ("CONT", (410, 200, 458, 216)), ("DED", (350, 294, 390, 308)),
               ("FLIR", (410, 294, 450, 308))]]
    return dict(nome="ICP", titolo="ICP", tipo="tastiera", schermo=None, aspetto=IB[2] / IB[3],
                schermo_rett=norm(IB, 235, 70, 235, 70), tasti=t, scritte=scritte, linee=[], viti=[])


p = dict(aereo="F-16C_50", titolo="F-16C Viper",
         schermi=[dict(nome="LEFT_MFCD", w=950, h=950), dict(nome="RIGHT_MFCD", w=950, h=950)],
         pannelli=[mfd("MFD_SX", "LEFT_MFCD", 24, "MFD sx"), mfd("MFD_DX", "RIGHT_MFCD", 25, "MFD dx"), icp()])


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 4) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


out = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili" / "F-16C_50.json"
out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
print(out, [len(x["tasti"]) for x in p["pannelli"]], "tasti")
