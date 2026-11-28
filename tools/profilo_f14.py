"""Genera agent/profili/F-14B.json e F-14BU.json: F-14B e F-14B Upgrade (Heatblur), pilota e RIO come schede.

Nomi in DCS (LoGetSelfData().Name): «F-14B» (Mods/aircraft/F14/entry.lua, make_flyable) e «F-14BU» (Mods/aircraft/F14BU/
entry.lua). Gli F-14A (F-14A-95-GR, F-14A-135-GR, ...) hanno lo stesso cockpit del B ma non sono nel compito.

Viewport esportati (clickabledata/device_init del mod, 28/11):
  F-14B : F14_VDI, F14_HSD (pilota); F14_TID, F14_DDD, F14_ECMD (RIO).
  F-14BU: F14_VDI (VDIR), F14_HSD (HSDR), F14_DDD, F14_ECMD (ECMDR), F14_CDNU, F14_ALE47. Il TID NON c'è: il PTID è un
          «bake» sul modello 3D (ptid/Indicator/init.lua: niente try_find_assigned_viewport). L'immagine del TID si vede
          solo come pagina «TID repeat» sull'HSD e sull'ECMD. Qui il PTID è una scheda senza schermo (20 tasti + manopole).
Comandi: device e numeri da F14_devices.lua (contatore da 8), F14_command_defs.lua (3000 + contatore), argomenti da
F14_draw_args.lua. Le manopole assolute (assi, tumbler, multiposizione) si muovono con «arg»: lo script Lua legge la
posizione e manda quella nuova; gli assi relativi dell'HSD (heading, course) mandano il passo (arg assente).

Misure: ogni schermo è quadrato (il viewport prende l'aspetto della finestra che gli si dà). In fila stanno in 1910 px
con 10 px fra uno e l'altro.
"""
import json, pathlib


def norm(box, x0, y0, x1, y1):
    bx, by, bw, bh = box
    return dict(x=(x0 - bx) / bw, y=(y0 - by) / bh, w=(x1 - x0) / bw, h=(y1 - y0) / bh)


class Pannello:
    def __init__(self, nome, titolo, W, H, schermo=None, rett=None):
        self.nome, self.titolo, self.box, self.schermo, self.rett = nome, titolo, (0, 0, W, H), schermo, rett
        self.t, self.scritte, self.occupato = [], [], []

    def _ingombro(self, id_, r):
        for i, (n, q) in enumerate(self.occupato):
            if not (r[2] <= q[0] or q[2] <= r[0] or r[3] <= q[1] or q[3] <= r[1]):
                raise SystemExit(f"{self.nome}: {id_} si sovrappone a {n}")
        W, H = self.box[2], self.box[3]
        if r[0] < 0 or r[1] < 0 or r[2] > W or r[3] > H:
            raise SystemExit(f"{self.nome}: {id_} fuori dal pannello")
        self.occupato.append((id_, r))

    def tasto(self, id_, et, cx, cy, w, h, dev, cmd, forma="tasto", **a):
        r = (cx - w / 2, cy - h / 2, cx + w / 2, cy + h / 2)
        self._ingombro(id_, r)
        self.t.append(dict(id=id_, et=et, forma=forma, dev=dev, cmd=cmd, **norm(self.box, *r), **a))

    def scritta(self, testo, cx, cy, w, h):
        self.scritte.append(dict(testo=testo, **norm(self.box, cx - w / 2, cy - h / 2, cx + w / 2, cy + h / 2)))

    def manopola(self, gid, et, cx, cy, dev, cmd, arg=None, passo=0.1, mn=0.0, mx=1.0):
        """pomello al centro, riquadri ◀ ▶ sotto, scritta sopra (ingombro: 112 x 118 px attorno a cx, cy)"""
        self._ingombro(gid + "/unità", (cx - 56, cy - 56, cx + 56, cy + 68))
        self.occupato.pop()
        pomo = norm(self.box, cx - 26, cy - 30, cx + 26, cy + 22)
        self.scritta(et, cx, cy - 46, 112, 16)
        for suff, sim, x0, d in [("SX", "◀", cx - 56, -1), ("DX", "▶", cx + 4, 1)]:
            r = (x0, cy + 30, x0 + 52, cy + 66)
            self._ingombro(f"{gid}_{suff}", r)
            a = dict(gruppo=gid, dir=d, pomo=pomo)
            if arg is None:      # asse relativo: ogni tocco manda ±passo
                a["passo"] = passo
            else:
                a.update(arg=arg, passo=passo, min=mn, max=mx)
            self.t.append(dict(id=f"{gid}_{suff}", et=sim, forma="manopola", dev=dev, cmd=cmd,
                               **norm(self.box, *r), **a))
        self.occupato.append((gid + "/pomo", (cx - 26, cy - 30, cx + 26, cy + 22)))
        self.occupato.append((gid + "/etichetta", (cx - 56, cy - 56, cx + 56, cy - 36)))

    def dict(self):
        W, H = self.box[2], self.box[3]
        return dict(nome=self.nome, titolo=self.titolo, tipo="mfd" if self.schermo else "tastiera",
                    schermo=self.schermo, aspetto=W / H,
                    schermo_rett=norm(self.box, *self.rett) if self.rett else norm(self.box, 0, 0, 0, 0),
                    tasti=self.t, scritte=self.scritte, linee=[], viti=[])


# device (F14_devices.lua)
CAP, VDI, HSD, TID, ECMD, RADAR, CDNU = 24, 42, 41, 43, 44, 39, 81

# colonne dei comandi a destra dello schermo (schermo 520 x 520 a sinistra, pannello 1010 x 620)
CX3 = [655, 785, 915]   # tre colonne di tasti larghi 120
KX2 = [690, 890]        # due colonne di manopole
KX3 = [660, 790, 920]   # tre colonne di manopole
SCHERMO = (30, 50, 550, 570)


def pannello_schermo(nome, titolo, vp, H=620):
    return Pannello(nome, titolo, 1010, H, schermo=vp, rett=SCHERMO)


def vdi(bu):
    p = pannello_schermo("VDI", "VDI (pilota)", "F14_VDI")
    ys = [140, 300, 460]
    unita = [("PWR", "PWR", 3214, 1010, 1.0, 0, 1), ("MODE", "MODE", 3224, 1019, 1.0, 0, 1)]
    if not bu:   # il landing mode del VDI nel B; nell'Upgrade è del HUD
        unita.append(("LAND", "LAND", 3225, 1018, 1.0, 0, 1))
    unita += [("BRT", "BRT", 3232, 1036, 0.1, 0, 1), ("CON", "CON", 3231, 1038, 0.1, 0, 1)]
    for i, (g, et, cmd, arg, passo, mn, mx) in enumerate(unita):
        p.manopola(g, et, KX2[i % 2], ys[i // 2], VDI, cmd, arg, passo, mn, mx)
    return p


def hsd(bu):
    p = pannello_schermo("HSD", "HSD (pilota)", "F14_HSD")
    # modi dell'HSD: comandi diretti (HSD_Display_Mode_NAV/TID/ECM), come i tasti dell'input di DCS
    for i, (g, et, cmd) in enumerate([("NAV", "NAV", 3236), ("TID", "TID", 3237), ("ECM", "ECM", 3238),
                                      ("TEST", "TEST", 3243)]):
        p.tasto(g, et, KX2[i % 2], 62 + 52 * (i // 2), 180, 44, HSD, cmd)
    p.manopola("HDG", "HDG", KX3[0], 250, HSD, 3241, None, 0.0582)
    p.manopola("CRS", "CRS", KX3[1], 250, HSD, 3242, None, 0.0582)
    p.manopola("BRT", "BRT", KX3[2], 250, HSD, 3240, 1043, 0.1)
    p.manopola("PWR", "PWR", KX3[0], 410, HSD, 3215, 1008, 1.0)
    p.manopola("OVRD", "ECM OVRD", KX3[1], 410, HSD, 3239, 1017, 1.0)
    return p


def tid_base():
    p = pannello_schermo("TID", "TID (RIO)", "F14_TID")
    b = [("NON_ATTK", "NON\nATTK", 3114), ("JAM", "JAM\nSTROBE", 3115), ("DLINK", "DATA\nLINK", 3116),
         ("SYM", "SYM\nELEM", 3117), ("ALT", "ALT\nNUM", 3118), ("EXPAND", "EXPAND", 3119),
         ("LZ", "LAUNCH\nZONE", 3120), ("VV", "VEL\nVECTOR", 3121), ("CLSN", "CLSN\nSTEER", 3122),
         ("HOLD", "TRACK\nHOLD", 3123)]
    for i, (g, et, cmd) in enumerate(b):
        p.tasto(g, et, KX2[i % 2], 60 + 52 * (i // 2), 180, 44, TID, cmd)
    # multiposizione: argomento 2005 (4 posizioni 0-1, passo 1/3), 2006 (5 posizioni da -1 a 1, passo 0,5)
    p.manopola("MODE", "MODE", KX3[0], 380, TID, 3112, 2005, 0.33333, 0.0, 1.0)
    p.manopola("RANGE", "RANGE", KX3[1], 380, TID, 3113, 2006, 0.5, -1.0, 1.0)
    p.manopola("BRT", "BRT", KX3[2], 380, TID, 3124, 48, 0.1)
    p.manopola("CON", "CON", KX3[0], 530, TID, 3125, 49, 0.1)
    return p


def ptid():
    """Upgrade: nessun viewport, solo i tasti attorno al PTID (PB1-7 a destra, PB8-13 sotto, PB14-20 a sinistra)"""
    p = Pannello("PTID", "PTID (RIO)", 900, 720)
    ys = [70 + 80 * i for i in range(7)]
    for i in range(7):
        p.tasto(f"PB{20 - i}", f"PB{20 - i}", 80, ys[i], 100, 56, TID, 3915 - i)       # sinistra, dall'alto
        p.tasto(f"PB{i + 1}", f"PB{i + 1}", 820, ys[i], 100, 56, TID, 3896 + i)        # destra, dall'alto
    for i in range(6):
        p.tasto(f"PB{13 - i}", f"PB{13 - i}", 200 + 100 * i + 0, 650, 90, 56, TID, 3908 - i)  # sotto, da sinistra
    p.scritta("PTID  (schermo non esportabile)", 450, 60, 400, 24)
    p.manopola("MODE", "PWR / MODE", 340, 190, TID, 3895, 773, 1 / 3, 0.0, 1.0)
    p.manopola("RBRT", "RASTER", 560, 190, TID, 3894, 770, 0.1)
    p.manopola("SBRT", "STROKE", 340, 380, TID, 3124, 771, 0.1)
    p.manopola("CON", "CONTRAST", 560, 380, TID, 3125, 772, 0.1)
    p.tasto("TCS", "TCS", 450, 530, 140, 56, TID, 3916)
    return p


def ddd():
    p = pannello_schermo("DDD", "DDD (RIO)", "F14_DDD")
    portate = [("R5", "5", 3450), ("R10", "10", 3451), ("R20", "20", 3452), ("R50", "50", 3453),
               ("R100", "100", 3454), ("R200", "200", 3455)]
    for i, (g, et, cmd) in enumerate(portate):
        p.tasto(g, et + " NM", CX3[i % 3], 50 + 46 * (i // 3), 120, 40, RADAR, cmd)
    modi = [("PSRCH", "P\nSRCH", 3457), ("TWSM", "TWS\nMAN", 3458), ("TWSA", "TWS\nAUTO", 3459),
            ("RWS", "RWS", 3460), ("PDSRCH", "PD\nSRCH", 3461), ("PSTT", "PSTT", 3462),
            ("PDSTT", "PDSTT", 3463), ("IFF", "IFF", 3464), ("RDR", "RADAR", 3466)]
    for i, (g, et, cmd) in enumerate(modi):
        p.tasto(g, et, CX3[i % 3], 170 + 48 * (i // 3), 120, 42, RADAR, cmd)
    # manopole: assi 23-26 (0-1) e multiposizione 79 (4 posizioni: barre) e 80 (4 posizioni: ampiezza)
    p.manopola("BRT", "BRT", KX3[0], 370, RADAR, 3476, 23, 0.1)
    p.manopola("PVID", "PULSE VID", KX3[1], 370, RADAR, 3477, 24, 0.1)
    p.manopola("ERASE", "ERASE", KX3[2], 370, RADAR, 3478, 25, 0.1)
    p.manopola("PGAIN", "PULSE GAIN", KX3[0], 520, RADAR, 3479, 26, 0.1)
    p.manopola("BARS", "EL BARS", KX3[1], 520, RADAR, 3442, 79, 0.33333, 0.0, 1.0)
    p.manopola("AZ", "AZ SCAN", KX3[2], 520, RADAR, 3443, 80, 0.33333, 0.0, 1.0)
    return p


def ecmd(bu):
    p = Pannello("ECMD", "ECMD (RIO)", 800, 460, schermo="F14_ECMD", rett=(20, 30, 420, 430))
    p.tasto("TEST", "TEST", 620, 70, 180, 50, ECMD, 3246)
    p.manopola("BRT", "BRT", 560, 220, ECMD, 3245, 2023, 0.1)
    if bu:    # anelli letali: tumbler a 2 posizioni
        p.manopola("RINGS", "LETHAL\nRINGS", 700, 220, ECMD, 3249, 869, 1.0)
    else:     # modo: tumbler a 2 posizioni
        p.manopola("MODE", "MODE", 700, 220, ECMD, 3247, 4102, 1.0)
    return p


def cap(bu):
    p = Pannello("CAP", "CAP (RIO)", 640, 720)
    # categoria: 6 posizioni (argomento 98, passo 0,2)
    p.manopola("CAT", "CATEGORY", 120, 100, CAP, 3530, 98, 0.2, 0.0, 1.0)
    p.tasto("TNG", "TNG\nNBR", 330, 80, 140, 56, CAP, 3528)
    p.tasto("PGM", "PGM\nRSTRT", 500, 80, 140, 56, CAP, 3529)
    for i in range(10):    # tasti 1-10 delle categorie, 5 per fila
        p.tasto(f"B{i + 1}", str(i + 1), 80 + 120 * (i % 5), 250 + 62 * (i // 5), 100, 50, CAP, 3518 + i)
    tast = [("LAT1", "1\nLAT", 3536), ("NBR2", "2\nNBR", 3537), ("SPD3", "3\nSPD", 3538),
            ("ALT4", "4\nALT", 3539), ("RNG5", "5\nRNG", 3540), ("LONG6", "6\nLONG", 3541),
            ("N7", "7", 3542), ("HDG8", "8\nHDG", 3543), ("N9", "9", 3544),
            ("NE", "N\n+E", 3533), ("BRG0", "0\nBRG", 3535), ("SW", "S\n-W", 3532)]
    for i, (g, et, cmd) in enumerate(tast):
        p.tasto(g, et, 110 + 130 * (i % 3), 440 + 68 * (i // 3), 120, 60, CAP, cmd, forma="tondo")
    p.tasto("CLR", "CLEAR", 540, 490, 120, 70, CAP, 3531)
    p.tasto("ENT", "ENTER", 540, 590, 120, 70, CAP, 3534)
    return p


def cdnu():
    p = Pannello("CDNU", "CDNU (RIO)", 1080, 780, schermo="F14_CDNU", rett=(90, 30, 450, 390))
    for j in range(4):    # LSK1-4 a sinistra, LSK5-8 a destra (CDNU_LSK1-4, CDNU_RSK1-4)
        p.tasto(f"LSK{j + 1}", "→", 45, 75 + 80 * j, 60, 44, CDNU, 3060 + j)
        p.tasto(f"LSK{j + 5}", "←", 495, 75 + 80 * j, 60, 44, CDNU, 3064 + j)
    for j in range(7):
        p.tasto(f"F{j + 1}", f"F{j + 1}", 55 + 74 * j, 430, 64, 40, CDNU, 3037 + j)
    funz = [("RNAV", 3052), ("STAT", 3053), ("CLR", 3054), ("IDX", 3055), ("FPLN", 3056), ("PROG", 3057),
            ("DIR", 3058), ("MARK", 3059)]
    for i, (g, cmd) in enumerate(funz):
        p.tasto(g, g, 66 + 98 * (i % 4), 490 + 50 * (i // 4), 90, 42, CDNU, cmd)
    p.tasto("MENU", "MENU", 70, 600, 96, 42, CDNU, 3044)
    for g, et, x, y, cmd in [("SU", "↑", 490, 480, 3045), ("SX", "←", 445, 540, 3047), ("DX", "→", 535, 540, 3048),
                             ("GIU", "↓", 490, 600, 3046)]:
        p.tasto(g, et, x, y, 56, 46, CDNU, cmd)
    for i in range(26):   # A-Z, 6 per riga
        c = chr(65 + i)
        p.tasto(c, c, 640 + 74 * (i % 6), 56 + 66 * (i // 6), 64, 54, CDNU, 3011 + i)
    num = "1234567890"
    cifre = {"1": 3002, "2": 3003, "3": 3004, "4": 3005, "5": 3006, "6": 3007, "7": 3008, "8": 3009, "9": 3010,
             "0": 3001}
    for i, c in enumerate(num):
        p.tasto(c, c, 640 + 80 * (i % 5), 420 + 66 * (i // 5), 70, 54, CDNU, cifre[c], forma="tondo")
    for i, (g, et, cmd) in enumerate([("PUNTO", ".", 3049), ("TRATTINO", "-", 3050), ("BARRA", "/", 3051)]):
        p.tasto(g, et, 640 + 80 * i, 552, 70, 54, CDNU, cmd)
    p.manopola("PWR", "PWR", 770, 670, CDNU, 3069, 797, 1.0)
    p.manopola("BRT", "BRT", 950, 670, CDNU, 3068, 806, 0.1)
    return p


def tondo(o):
    if isinstance(o, dict):
        return {k: (round(v, 5) if isinstance(v, float) else tondo(v)) for k, v in o.items()}
    if isinstance(o, list):
        return [tondo(x) for x in o]
    return o


def profilo(aereo, titolo, bu):
    if bu:
        pann = [vdi(bu), hsd(bu), ptid(), ddd(), cap(bu), cdnu(), ecmd(bu)]
        sch = [("F14_VDI", 400), ("F14_HSD", 400), ("F14_DDD", 420), ("F14_CDNU", 400), ("F14_ECMD", 220)]
    else:
        pann = [vdi(bu), hsd(bu), tid_base(), ddd(), cap(bu), ecmd(bu)]
        sch = [("F14_VDI", 340), ("F14_HSD", 340), ("F14_TID", 520), ("F14_DDD", 420), ("F14_ECMD", 220)]
    assert sum(w for _, w in sch) + 10 * (len(sch) - 1) <= 1910
    return dict(aereo=aereo, titolo=titolo, schermi=[dict(nome=n, w=w, h=w) for n, w in sch],
                pannelli=[x.dict() for x in pann])


cartella = pathlib.Path(__file__).resolve().parent.parent / "agent" / "profili"
for aereo, titolo, bu in [("F-14B", "F-14B Tomcat (pilota e RIO)", False),
                          ("F-14BU", "F-14B Upgrade Tomcat (pilota e RIO)", True)]:
    p = profilo(aereo, titolo, bu)
    out = cartella / f"{aereo}.json"
    out.write_text(json.dumps(tondo(p), ensure_ascii=False, indent=1) + "\n")
    print(out, {x["nome"]: len(x["tasti"]) for x in p["pannelli"]})
