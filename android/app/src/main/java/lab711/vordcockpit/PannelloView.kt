package lab711.vordcockpit

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapShader
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.view.MotionEvent
import android.view.View
import kotlin.math.max
import kotlin.math.min
import kotlin.random.Random

// Sopra il video: schede sottili, cornici realistiche (metallo scuro opaco, viti, tacche, scritte stampate),
// tasti come cappucci veri con le scritte retroilluminate in verde NVIS. Premuto: il cappuccio affonda e la scritta si
// accende di più (scelte dell'utente del 22/11). Gli schermi restano «bucati»: lì sotto si vede il video.

class PannelloView(context: Context) : View(context) {
    var tocco: (pannello: String, tasto: String, giu: Boolean) -> Unit = { _, _, _ -> }
    var cambiataDisposizione: (List<Finestra>) -> Unit = {}
    var impostazioni: () -> Unit = {}

    var config: Configurazione? = null
        set(v) { field = v; scheda = 0; ricalcola() }
    var modo: Modo = Modo.SINGOLO
        set(v) { field = v; scheda = 0; ricalcola() }
    var stato: String = ""
        set(v) { field = v; invalidate() }

    private var scheda = 0
    private var schede: List<Scheda> = emptyList()
    private var posati: List<Posato> = emptyList()
    private var rettSchede: List<Rett> = emptyList()
    private var rettImpostazioni = Rett(0f, 0f, 0f, 0f)
    private val premuti = mutableMapOf<Int, Pair<Posato, Tasto>>() // dito → tasto

    private val dp = resources.displayMetrics.density
    private val altSchede get() = 30 * dp

    // colori
    private val verdeSpento = 0xFF3F9A5A.toInt()   // scritte retroilluminate a riposo
    private val verdeAcceso = 0xFFB4FFC6.toInt()   // scritta del tasto premuto
    private val verdeAlone = 0xFF5CFF8A.toInt()
    private val stampato = 0xFFC8CDD0.toInt()      // scritte stampate sulla cornice

    // grana del metallo: puntini casuali, una volta sola
    private val grana: BitmapShader = Bitmap.createBitmap(96, 96, Bitmap.Config.ARGB_8888).let { b ->
        val r = Random(711)
        for (y in 0 until 96) for (x in 0 until 96) {
            val a = r.nextInt(0, 22)
            b.setPixel(x, y, if (r.nextBoolean()) (a shl 24) or 0xFFFFFF else (a shl 24))
        }
        BitmapShader(b, Shader.TileMode.REPEAT, Shader.TileMode.REPEAT)
    }

    private val pMetallo = Paint(Paint.ANTI_ALIAS_FLAG)
    private val pGrana = Paint(Paint.ANTI_ALIAS_FLAG).apply { shader = grana }
    private val pLinea = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; strokeCap = Paint.Cap.ROUND }
    private val pPieno = Paint(Paint.ANTI_ALIAS_FLAG)
    private val pTesto = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        textAlign = Paint.Align.CENTER; typeface = Typeface.create("sans-serif-condensed", Typeface.BOLD)
    }
    private val pScheda = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        textAlign = Paint.Align.CENTER; textSize = 13 * dp; typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
    }
    private val pStato = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF9FB2BF.toInt(); textSize = 14 * dp }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) = ricalcola()

    private fun ricalcola() {
        val c = config
        val w = width.toFloat(); val h = height.toFloat()
        schede = if (c == null) emptyList() else Disposizione.schede(c.pannelli, modo)
        if (scheda >= schede.size) scheda = 0
        val nS = schede.size
        val larghezzaScheda = if (nS == 0) 0f else min(150 * dp, (w - 48 * dp) / nS)
        rettSchede = (0 until nS).map { Rett(it * larghezzaScheda, 0f, larghezzaScheda, altSchede) }
        rettImpostazioni = Rett(w - 44 * dp, 0f, 44 * dp, altSchede)
        posati = if (nS == 0) emptyList() else Disposizione.posa(schede[scheda], 0f, altSchede, w, h - altSchede, 8 * dp)
        premuti.clear()
        cambiataDisposizione(if (c == null) emptyList() else posati.mapNotNull { p ->
            val s = p.pannello.schermo?.let { c.schermi[it] } ?: return@mapNotNull null
            Finestra(s, p.schermo)
        })
        invalidate()
    }

    override fun onDraw(cv: Canvas) {
        disegnaSchede(cv)
        for (p in posati) disegnaPannello(cv, p)
        if (stato.isNotEmpty()) {
            // stato ben visibile (per esempio «Ricollego…» durante un intoppo della rete): fascia scura in basso
            pPieno.shader = null
            pPieno.color = 0xD0101418.toInt()
            cv.drawRect(0f, height - 34 * dp, width.toFloat(), height.toFloat(), pPieno)
            cv.drawText(stato, 12 * dp, height - 11 * dp, pStato)
        }
    }

    // --- schede: sottili e discrete ---
    private fun disegnaSchede(cv: Canvas) {
        pPieno.shader = null
        pPieno.color = 0xFF0C0F11.toInt()
        cv.drawRect(0f, 0f, width.toFloat(), altSchede, pPieno)
        for ((i, r) in rettSchede.withIndex()) {
            val attiva = i == scheda
            pScheda.color = if (attiva) verdeAcceso else 0xFF7D8A93.toInt()
            cv.drawText(schede[i].titolo, r.x + r.w / 2, r.y + r.h / 2 + 4.5f * dp, pScheda)
            if (attiva) {
                pPieno.color = verdeSpento
                cv.drawRect(r.x + r.w * 0.2f, r.giu - 2 * dp, r.dx - r.w * 0.2f, r.giu, pPieno)
            }
        }
        pScheda.color = 0xFF7D8A93.toInt()
        cv.drawText("⚙", rettImpostazioni.x + rettImpostazioni.w / 2, rettImpostazioni.y + rettImpostazioni.h / 2 + 5 * dp, pScheda)
    }

    // --- pannello: cornice, schermo, tacche, viti, scritte, tasti ---
    private fun disegnaPannello(cv: Canvas, p: Posato) {
        val r = p.r
        val u = min(r.w, r.h) // unità per spessori e testi
        val raggio = u * 0.035f
        val s = p.schermo
        val conVideo = p.pannello.schermo != null

        // cornice con il buco dello schermo (pari-dispari: sotto si vede il video)
        val path = Path().apply {
            fillType = Path.FillType.EVEN_ODD
            addRoundRect(r.rf(), raggio, raggio, Path.Direction.CW)
            if (conVideo) addRect(s.rf(), Path.Direction.CW)
        }
        pMetallo.shader = LinearGradient(r.x, r.y, r.x, r.giu, 0xFF34383B.toInt(), 0xFF222527.toInt(), Shader.TileMode.CLAMP)
        cv.drawPath(path, pMetallo)
        cv.drawPath(path, pGrana)
        // spigoli: luce in alto, ombra in basso
        pLinea.strokeWidth = u * 0.006f
        pLinea.color = 0x40FFFFFF
        cv.drawLine(r.x + raggio, r.y + pLinea.strokeWidth, r.dx - raggio, r.y + pLinea.strokeWidth, pLinea)
        pLinea.color = 0xC0000000.toInt()
        cv.drawLine(r.x + raggio, r.giu - pLinea.strokeWidth, r.dx - raggio, r.giu - pLinea.strokeWidth, pLinea)

        // incasso dello schermo: bordo scuro e un filo di luce sotto
        val bordo = u * 0.012f
        pLinea.strokeWidth = bordo
        pLinea.color = 0xFF0A0B0C.toInt()
        cv.drawRect(s.x - bordo / 2, s.y - bordo / 2, s.dx + bordo / 2, s.giu + bordo / 2, pLinea)
        pLinea.strokeWidth = u * 0.004f
        pLinea.color = 0x30FFFFFF
        cv.drawLine(s.x - bordo, s.giu + bordo, s.dx + bordo, s.giu + bordo, pLinea)
        if (!conVideo) {
            // vetro spento (il CDU dell'A-10C II non si esporta)
            pPieno.shader = LinearGradient(s.x, s.y, s.dx, s.giu, 0xFF14191B.toInt(), 0xFF070909.toInt(), Shader.TileMode.CLAMP)
            cv.drawRect(s.rf(), pPieno)
            pPieno.shader = LinearGradient(s.x, s.y, s.x + s.w * 0.6f, s.y + s.h * 0.6f, 0x18FFFFFF, 0x00FFFFFF, Shader.TileMode.CLAMP)
            cv.drawRect(s.rf(), pPieno)
            pPieno.shader = null
        }

        // tacche stampate
        pLinea.strokeWidth = u * 0.005f
        pLinea.color = stampato
        for (l in p.pannello.linee) {
            val a = r.dentro(Rett(l.x, l.y, 0f, 0f))
            cv.drawLine(a.x, a.y, a.x + l.w * r.w, a.y + l.h * r.h, pLinea)
        }
        // viti
        for (v in p.pannello.viti) disegnaVite(cv, r.x + v.x * r.w, r.y + v.y * r.h, u * 0.016f)
        // scritte stampate
        pTesto.clearShadowLayer()
        pTesto.color = stampato
        for (sc in p.pannello.scritte) {
            val q = r.dentro(sc.r)
            val righe = sc.testo.split("\n")
            pTesto.textSize = q.h / righe.size * 0.82f
            for ((k, riga) in righe.withIndex())
                cv.drawText(riga, q.x + q.w / 2, q.y + pTesto.textSize * (k + 0.9f), pTesto)
        }

        // tasti: i rocker e le manopole si disegnano per gruppo (un cappuccio solo per le due metà)
        val fatti = mutableSetOf<String>()
        for (t in p.pannello.tasti) {
            when (t.forma) {
                "rocker", "manopola" -> {
                    val g = t.gruppo ?: t.id
                    if (g in fatti) continue
                    fatti += g
                    val meta = p.pannello.tasti.filter { it.gruppo == g }
                    if (t.forma == "rocker") disegnaRocker(cv, p, g, meta, u) else disegnaManopola(cv, p, meta, u)
                }
                "pomo" -> {} // si preme il pomello della manopola: lo disegna la manopola del suo gruppo
                else -> disegnaTasto(cv, p, t, u)
            }
        }
    }

    private fun premuto(p: Posato, t: Tasto) = premuti.values.any { it.first === p && it.second === t }

    private fun disegnaVite(cv: Canvas, x: Float, y: Float, rr: Float) {
        pPieno.shader = RadialGradient(x - rr * 0.3f, y - rr * 0.3f, rr * 1.3f, 0xFF6A6F72.toInt(), 0xFF2A2D2F.toInt(), Shader.TileMode.CLAMP)
        cv.drawCircle(x, y, rr, pPieno)
        pPieno.shader = null
        pLinea.color = 0xFF16181A.toInt()
        pLinea.strokeWidth = rr * 0.28f
        cv.drawLine(x - rr * 0.65f, y + rr * 0.25f, x + rr * 0.65f, y - rr * 0.25f, pLinea)
    }

    /** cappuccio di gomma: ombra sotto, superficie in rilievo; premuto = più basso e più scuro */
    private fun disegnaCappuccio(cv: Canvas, q: Rett, tondo: Boolean, giu: Boolean, u: Float) {
        val aff = if (giu) q.h * 0.05f else 0f
        val rq = if (tondo) min(q.w, q.h) / 2 else min(q.w, q.h) * 0.14f
        if (!giu) {
            pPieno.shader = null
            pPieno.color = 0xD0050606.toInt()
            val o = q.h * 0.06f
            if (tondo) cv.drawCircle(q.x + q.w / 2, q.y + q.h / 2 + o, rq, pPieno)
            else cv.drawRoundRect(q.x, q.y + o, q.dx, q.giu + o, rq, rq, pPieno)
        }
        val alto = if (giu) 0xFF3E4447.toInt() else 0xFF5C6266.toInt()
        val basso = if (giu) 0xFF2C3133.toInt() else 0xFF3B4044.toInt()
        pPieno.shader = LinearGradient(q.x, q.y + aff, q.x, q.giu + aff, alto, basso, Shader.TileMode.CLAMP)
        if (tondo) cv.drawCircle(q.x + q.w / 2, q.y + q.h / 2 + aff, rq, pPieno)
        else cv.drawRoundRect(q.x, q.y + aff, q.dx, q.giu + aff, rq, rq, pPieno)
        pPieno.shader = null
        // filo di luce sul bordo alto
        pLinea.strokeWidth = max(1f, q.h * 0.035f)
        pLinea.color = if (giu) 0x14FFFFFF else 0x38FFFFFF
        if (tondo) cv.drawArc(RectF(q.x + q.w * 0.12f, q.y + q.h * 0.12f + aff, q.dx - q.w * 0.12f, q.giu - q.h * 0.12f + aff), 200f, 140f, false, pLinea)
        else cv.drawLine(q.x + rq, q.y + q.h * 0.07f + aff, q.dx - rq, q.y + q.h * 0.07f + aff, pLinea)
    }

    /** scritta retroilluminata: verde NVIS, più accesa e con alone quando il tasto è premuto */
    private fun scrittaLuce(cv: Canvas, testo: String, cx: Float, cy: Float, dim: Float, giu: Boolean) {
        if (testo.isEmpty()) return
        pTesto.textSize = dim
        pTesto.color = if (giu) verdeAcceso else verdeSpento
        if (giu) pTesto.setShadowLayer(dim * 0.5f, 0f, 0f, verdeAlone) else pTesto.clearShadowLayer()
        val righe = testo.split("\n")
        val base = cy - (righe.size - 1) * dim * 0.55f + dim * 0.36f
        for ((k, riga) in righe.withIndex()) cv.drawText(riga, cx, base + k * dim * 1.1f, pTesto)
        pTesto.clearShadowLayer()
    }

    private fun disegnaTasto(cv: Canvas, p: Posato, t: Tasto, u: Float) {
        val q = p.tasto(t)
        val giu = premuto(p, t)
        val tondo = t.forma == "tondo"
        disegnaCappuccio(cv, q, tondo, giu, u)
        val aff = if (giu) q.h * 0.05f else 0f
        if (t.forma == "osb") {
            // OSB: il quadratino inciso, retroilluminato
            val m = q.w * 0.3f
            pLinea.strokeWidth = max(1f, q.w * 0.06f)
            pLinea.color = if (giu) verdeAcceso else verdeSpento
            if (giu) pLinea.setShadowLayer(q.w * 0.2f, 0f, 0f, verdeAlone)
            cv.drawRect(q.x + m, q.y + m + aff, q.dx - m, q.giu - m + aff, pLinea)
            pLinea.clearShadowLayer()
            return
        }
        val n = max(1, t.etichetta.split("\n").maxOf { it.length })
        val dim = if (t.etichetta.length == 1 && !t.etichetta[0].isLetterOrDigit()) q.h * 0.62f else min(q.h * 0.46f, q.w * 1.5f / max(2, n))
        scrittaLuce(cv, t.etichetta, q.x + q.w / 2, q.y + q.h / 2 + aff, dim, giu)
    }

    /** rocker: un cappuccio solo; ogni metà affonda per conto suo; il nome del gruppo in mezzo se è corto */
    private fun disegnaRocker(cv: Canvas, p: Posato, g: String, meta: List<Tasto>, u: Float) {
        val qq = meta.map { p.tasto(it) }
        val tutto = Rett(qq.minOf { it.x }, qq.minOf { it.y }, qq.maxOf { it.dx } - qq.minOf { it.x }, qq.maxOf { it.giu } - qq.minOf { it.y })
        val verticale = tutto.h > tutto.w
        val qualcunoGiu = meta.any { premuto(p, it) }
        disegnaCappuccio(cv, tutto, false, false, u)
        for ((t, q) in meta.zip(qq)) {
            val giu = premuto(p, t)
            if (giu) disegnaCappuccio(cv, q, false, true, u)
            val dim = if (verticale) min(q.w * 0.42f, q.h * 0.42f) else min(q.h * 0.42f, q.w * 0.5f)
            // le metà del rocker: «+/−» o frecce vicino al bordo esterno, il nome del gruppo resta in mezzo
            val cx = q.x + q.w / 2
            val cy = if (verticale && meta.size == 2) (if (q.y <= tutto.y + 1) q.y + q.h * 0.32f else q.y + q.h * 0.68f) else q.y + q.h / 2
            val cxx = if (!verticale && meta.size == 2 && g.length <= 3) (if (q.x <= tutto.x + 1) q.x + q.w * 0.3f else q.x + q.w * 0.7f) else cx
            scrittaLuce(cv, t.etichetta, cxx, cy, dim, giu)
        }
        // nome del gruppo (ADJ, DSP, CON, BRT, SYM) stampato sul cappuccio, in mezzo
        if (g.length <= 3 && g.all { it.isLetter() }) {
            val dim = if (verticale) tutto.w * 0.34f else tutto.h * 0.4f
            scrittaLuce(cv, g, tutto.x + tutto.w / 2, tutto.y + tutto.h / 2, dim, qualcunoGiu)
        }
        // linea di separazione fra le metà
        pLinea.strokeWidth = max(1f, u * 0.002f)
        pLinea.color = 0x50000000
        if (meta.size == 2 && !(g.length <= 3 && g.all { it.isLetter() })) {
            if (verticale) cv.drawLine(tutto.x + tutto.w * 0.15f, tutto.y + tutto.h / 2, tutto.dx - tutto.w * 0.15f, tutto.y + tutto.h / 2, pLinea)
            else cv.drawLine(tutto.x + tutto.w / 2, tutto.y + tutto.h * 0.15f, tutto.x + tutto.w / 2, tutto.giu - tutto.h * 0.15f, pLinea)
        }
    }

    /**
     * manopola zigrinata. Coi riquadri (profili dal 23/11): il pomello sta in «pomo» e si gira toccando i due riquadri
     * discreti ◀ ▶ accanto; senza (profili vecchi): si gira toccando la metà sinistra o destra del pomello.
     */
    private fun disegnaManopola(cv: Canvas, p: Posato, meta: List<Tasto>, u: Float) {
        val pomo = meta.firstNotNullOfOrNull { it.pomo }
        val qq = if (pomo != null) listOf(p.r.dentro(pomo)) else meta.map { p.tasto(it) }
        if (pomo != null) for (t in meta) if (t.forma == "manopola") disegnaRiquadro(cv, p.tasto(t), t.etichetta, premuto(p, t), u)
        val x0 = qq.minOf { it.x }; val x1 = qq.maxOf { it.dx }; val y0 = qq.minOf { it.y }; val y1 = qq.maxOf { it.giu }
        val cx = (x0 + x1) / 2; val cy = (y0 + y1) / 2
        val rr = min(x1 - x0, y1 - y0) / 2 * 0.95f
        pPieno.shader = null
        pPieno.color = 0xD0050606.toInt()
        cv.drawCircle(cx, cy + rr * 0.08f, rr, pPieno)
        pPieno.shader = RadialGradient(cx - rr * 0.3f, cy - rr * 0.4f, rr * 1.4f, 0xFF4A4F53.toInt(), 0xFF1C1F21.toInt(), Shader.TileMode.CLAMP)
        cv.drawCircle(cx, cy, rr, pPieno)
        pPieno.shader = null
        // zigrinatura
        pLinea.strokeWidth = max(1f, rr * 0.05f)
        pLinea.color = 0x40000000
        for (k in 0 until 18) {
            val a = Math.toRadians(k * 20.0)
            cv.drawLine(cx + (rr * 0.82f * Math.cos(a)).toFloat(), cy + (rr * 0.82f * Math.sin(a)).toFloat(),
                cx + (rr * Math.cos(a)).toFloat(), cy + (rr * Math.sin(a)).toFloat(), pLinea)
        }
        // indice
        val giu = meta.any { premuto(p, it) }
        pLinea.strokeWidth = max(1.5f, rr * 0.12f)
        pLinea.color = if (giu) verdeAcceso else stampato
        cv.drawLine(cx, cy - rr * 0.15f, cx, cy - rr * 0.75f, pLinea)
    }

    /** riquadro discreto per girare una manopola: bordo sottile, fondo appena più scuro, freccia piccola */
    private fun disegnaRiquadro(cv: Canvas, q: Rett, freccia: String, giu: Boolean, u: Float) {
        val rr = min(q.w, q.h) * 0.18f
        val f = RectF(q.x, q.y, q.dx, q.giu)
        pPieno.shader = null
        pPieno.color = if (giu) 0x5528A060 else 0x38000000
        cv.drawRoundRect(f, rr, rr, pPieno)
        pLinea.strokeWidth = max(1f, u * 0.003f)
        pLinea.color = if (giu) verdeAcceso else (stampato and 0x00FFFFFF) or 0x70000000
        cv.drawRoundRect(f, rr, rr, pLinea)
        pTesto.clearShadowLayer()
        pTesto.color = if (giu) verdeAcceso else (stampato and 0x00FFFFFF) or 0xB0000000.toInt()
        pTesto.textSize = min(q.w, q.h) * 0.42f
        cv.drawText(freccia, q.x + q.w / 2, q.y + q.h / 2 + pTesto.textSize * 0.36f, pTesto)
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(e: MotionEvent): Boolean {
        when (e.actionMasked) {
            MotionEvent.ACTION_DOWN, MotionEvent.ACTION_POINTER_DOWN -> {
                val i = e.actionIndex
                val x = e.getX(i); val y = e.getY(i)
                if (y < altSchede) {
                    if (rettImpostazioni.contiene(x, y)) impostazioni()
                    else rettSchede.indexOfFirst { it.contiene(x, y) }.takeIf { it >= 0 && it != scheda }?.let {
                        rilasciaTutti(); scheda = it; ricalcola()
                    }
                    return true
                }
                for (p in posati) for (t in p.pannello.tasti) if (p.tasto(t).contiene(x, y)) {
                    premuti[e.getPointerId(i)] = p to t
                    tocco(p.pannello.nome, t.id, true)
                    invalidate()
                    return true
                }
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_POINTER_UP -> {
                premuti.remove(e.getPointerId(e.actionIndex))?.let { (p, t) -> tocco(p.pannello.nome, t.id, false); invalidate() }
            }
            MotionEvent.ACTION_CANCEL -> rilasciaTutti()
        }
        return true
    }

    /** per le schermate di prova: preme il tasto «id» del pannello «nome» come un dito */
    internal fun premiPerProva(nome: String, id: String) {
        val p = posati.firstOrNull { it.pannello.nome == nome } ?: return
        val t = p.pannello.tasti.firstOrNull { it.id == id } ?: return
        premuti[premuti.size + 100] = p to t
        invalidate()
    }

    private fun rilasciaTutti() {
        for ((p, t) in premuti.values) tocco(p.pannello.nome, t.id, false)
        premuti.clear()
        invalidate()
    }

    private fun Rett.rf() = RectF(x, y, dx, giu)
}
