package lab711.vordcockpit

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.view.MotionEvent
import android.view.View
import kotlin.math.min

// Sopra il video: schede, cornici realistiche dei pannelli, tasti (illuminati finché li tieni premuti, scelta
// dell'utente: niente vibrazione), riga di stato e pulsante delle impostazioni. Gli schermi restano «bucati»: lì
// sotto si vede il video.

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
    private val altSchede get() = 44 * dp

    // colori: ardesia scura, tasti grigio-blu, luce verde-acqua quando premuti
    private val pCornice = Paint(Paint.ANTI_ALIAS_FLAG)
    private val pBordo = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; color = 0xFF0E1317.toInt() }
    private val pVite = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF56636E.toInt() }
    private val pTasto = Paint(Paint.ANTI_ALIAS_FLAG)
    private val pTastoLuce = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF7FE0C8.toInt() }
    private val pTastoBordo = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; color = 0xFF11171C.toInt() }
    private val pTastoRiflesso = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; color = 0x30FFFFFF }
    private val pTesto = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFFDDE4E8.toInt(); textAlign = Paint.Align.CENTER; typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    }
    private val pVetro = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF0A1014.toInt() }
    private val pScheda = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF26313A.toInt() }
    private val pSchedaAttiva = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF3E5566.toInt() }
    private val pStato = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF9FB2BF.toInt(); textSize = 14 * dp }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) = ricalcola()

    private fun ricalcola() {
        val c = config
        val w = width.toFloat(); val h = height.toFloat()
        schede = if (c == null) emptyList() else Disposizione.schede(c.pannelli, modo)
        if (scheda >= schede.size) scheda = 0
        val nS = schede.size
        val larghezzaScheda = if (nS == 0) 0f else min(220 * dp, (w - 60 * dp) / nS)
        rettSchede = (0 until nS).map { Rett(it * larghezzaScheda, 0f, larghezzaScheda - 4 * dp, altSchede) }
        rettImpostazioni = Rett(w - 52 * dp, 0f, 52 * dp, altSchede)
        posati = if (nS == 0) emptyList() else Disposizione.posa(schede[scheda], 0f, altSchede, w, h - altSchede, 10 * dp)
        premuti.clear()
        cambiataDisposizione(if (c == null) emptyList() else posati.mapNotNull { p ->
            val s = p.pannello.schermo?.let { c.schermi[it] } ?: return@mapNotNull null
            Finestra(s, p.schermo)
        })
        invalidate()
    }

    override fun onDraw(cv: Canvas) {
        // schede in alto
        for ((i, r) in rettSchede.withIndex()) {
            cv.drawRoundRect(r.rf(), 8 * dp, 8 * dp, if (i == scheda) pSchedaAttiva else pScheda)
            pTesto.textSize = 16 * dp
            cv.drawText(schede[i].titolo, r.x + r.w / 2, r.y + r.h / 2 + 6 * dp, pTesto)
        }
        pTesto.textSize = 22 * dp
        cv.drawText("⚙", rettImpostazioni.x + rettImpostazioni.w / 2, rettImpostazioni.y + rettImpostazioni.h / 2 + 8 * dp, pTesto)
        // cornici e tasti
        for (p in posati) disegnaPannello(cv, p)
        if (stato.isNotEmpty()) cv.drawText(stato, 12 * dp, height - 12 * dp, pStato)
    }

    private fun disegnaPannello(cv: Canvas, p: Posato) {
        val r = p.r
        val raggio = r.w * 0.04f
        pCornice.shader = LinearGradient(r.x, r.y, r.x, r.giu, 0xFF46525C.toInt(), 0xFF2A333A.toInt(), Shader.TileMode.CLAMP)
        // cornice col buco dello schermo (pari-dispari): sotto si vede il video
        val s = p.schermo
        val path = Path().apply {
            fillType = Path.FillType.EVEN_ODD
            addRoundRect(r.rf(), raggio, raggio, Path.Direction.CW)
            if (p.pannello.schermo != null) addRect(s.rf(), Path.Direction.CW)
        }
        cv.drawPath(path, pCornice)
        pBordo.strokeWidth = r.w * 0.006f
        cv.drawRoundRect(r.rf(), raggio, raggio, pBordo)
        if (p.pannello.schermo == null) cv.drawRect(s.rf(), pVetro) // CDU: finestra vuota (l'A-10C II non la esporta)
        cv.drawRect(s.rf(), pBordo)
        // viti negli angoli, per l'aspetto
        val v = r.w * 0.012f
        for ((x, y) in listOf(r.x + r.w * 0.03f to r.y + r.w * 0.03f, r.dx - r.w * 0.03f to r.y + r.w * 0.03f,
                r.x + r.w * 0.03f to r.giu - r.w * 0.03f, r.dx - r.w * 0.03f to r.giu - r.w * 0.03f))
            if (p.pannello.tipo == "tastiera") cv.drawCircle(x, y, v, pVite)
        for (t in p.pannello.tasti) {
            val q = p.tasto(t)
            val acceso = premuti.values.any { it.first === p && it.second === t }
            val rq = min(q.w, q.h) * 0.18f
            if (acceso) {
                cv.drawRoundRect(q.rf(), rq, rq, pTastoLuce)
            } else {
                pTasto.shader = LinearGradient(q.x, q.y, q.x, q.giu, 0xFF4B5863.toInt(), 0xFF2F3941.toInt(), Shader.TileMode.CLAMP)
                cv.drawRoundRect(q.rf(), rq, rq, pTasto)
                pTastoRiflesso.strokeWidth = q.h * 0.04f
                cv.drawLine(q.x + rq, q.y + q.h * 0.06f, q.dx - rq, q.y + q.h * 0.06f, pTastoRiflesso)
            }
            pTastoBordo.strokeWidth = q.h * 0.05f
            cv.drawRoundRect(q.rf(), rq, rq, pTastoBordo)
            if (t.etichetta.isNotEmpty()) {
                val righe = t.etichetta.split("\n")
                pTesto.textSize = min(q.h * 0.42f / righe.size, q.w * 0.9f / maxOf(2, righe.maxOf { it.length }) * 1.6f)
                pTesto.color = if (acceso) 0xFF0B1A14.toInt() else 0xFFDDE4E8.toInt()
                val base = q.y + q.h / 2 - (righe.size - 1) * pTesto.textSize * 0.55f + pTesto.textSize * 0.35f
                for ((k, riga) in righe.withIndex()) cv.drawText(riga, q.x + q.w / 2, base + k * pTesto.textSize * 1.1f, pTesto)
                pTesto.color = 0xFFDDE4E8.toInt()
            }
        }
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

    private fun rilasciaTutti() {
        for ((p, t) in premuti.values) tocco(p.pannello.nome, t.id, false)
        premuti.clear()
        invalidate()
    }

    private fun Rett.rf() = RectF(x, y, dx, giu)
}
