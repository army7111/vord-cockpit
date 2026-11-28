package lab711.vordcockpit

import org.json.JSONObject

// Quello che arriva dall'agent: dove stanno gli schermi nel video e come sono fatti i pannelli (cornici e tasti)
// dell'aereo. L'app non sa niente degli aerei: disegna quello che il profilo dice.

data class Rett(val x: Float, val y: Float, val w: Float, val h: Float) {
    val dx get() = x + w
    val giu get() = y + h
    fun contiene(px: Float, py: Float) = px >= x && px < dx && py >= y && py < giu
    /** il rettangolo r (in frazioni 0-1 di questo) in coordinate assolute */
    fun dentro(r: Rett) = Rett(x + r.x * w, y + r.y * h, r.w * w, r.h * h)
}

// pomo: per le manopole coi riquadri ◀ ▶, dove si disegna il pomello (il tasto «r» è il riquadro da toccare)
data class Tasto(val id: String, val etichetta: String, val r: Rett, val forma: String = "tasto", val gruppo: String? = null,
                 val pomo: Rett? = null)

data class Scritta(val testo: String, val r: Rett)

data class Pannello(
    val nome: String,
    val titolo: String,
    val tipo: String,          // "mfd" (schermo con tasti attorno) | "tastiera"
    val schermo: String?,      // viewport di DCS nel video, null = niente video (CDU dell'A-10C II)
    val aspetto: Float,        // larghezza / altezza
    val schermoRett: Rett,     // dove sta lo schermo dentro il pannello (frazioni)
    val tasti: List<Tasto>,
    val scritte: List<Scritta> = emptyList(), // scritte stampate sulla cornice
    val linee: List<Rett> = emptyList(),      // tacche: da (x, y) a (x + w, y + h)
    val viti: List<Rett> = emptyList(),       // viti: centro in (x, y)
)

data class Configurazione(
    val aereo: String,
    val videoW: Int,
    val videoH: Int,
    val schermi: Map<String, Rett>, // nome viewport → rettangolo in pixel del video
    val pannelli: List<Pannello>,
) {
    companion object {
        fun da(j: JSONObject): Configurazione {
            val sc = mutableMapOf<String, Rett>()
            val ja = j.optJSONArray("schermi")
            for (i in 0 until (ja?.length() ?: 0)) {
                val s = ja!!.getJSONObject(i)
                sc[s.getString("nome")] = Rett(s.getInt("x").toFloat(), s.getInt("y").toFloat(), s.getInt("w").toFloat(), s.getInt("h").toFloat())
            }
            val pp = mutableListOf<Pannello>()
            val pa = j.optJSONArray("pannelli")
            for (i in 0 until (pa?.length() ?: 0)) {
                val p = pa!!.getJSONObject(i)
                val tt = mutableListOf<Tasto>()
                val ta = p.getJSONArray("tasti")
                for (k in 0 until ta.length()) {
                    val t = ta.getJSONObject(k)
                    tt += Tasto(t.getString("id"), t.optString("et", ""), rett(t), t.optString("forma", "tasto"),
                        if (t.has("gruppo")) t.getString("gruppo") else null,
                        t.optJSONObject("pomo")?.let { rett(it) })
                }
                pp += Pannello(
                    p.getString("nome"), p.optString("titolo", p.getString("nome")), p.optString("tipo", "mfd"),
                    if (p.isNull("schermo")) null else p.optString("schermo"), p.optDouble("aspetto", 1.0).toFloat(),
                    rett(p.getJSONObject("schermo_rett")), tt,
                    lista(p, "scritte") { Scritta(it.getString("testo"), rett(it)) },
                    lista(p, "linee") { rett(it) }, lista(p, "viti") { rett(it) },
                )
            }
            return Configurazione(j.optString("aereo"), j.optInt("video_w"), j.optInt("video_h"), sc, pp)
        }

        private fun <T> lista(p: JSONObject, nome: String, f: (JSONObject) -> T): List<T> {
            val a = p.optJSONArray(nome) ?: return emptyList()
            return (0 until a.length()).map { f(a.getJSONObject(it)) }
        }

        private fun rett(o: JSONObject) =
            Rett(o.getDouble("x").toFloat(), o.getDouble("y").toFloat(), o.getDouble("w").toFloat(), o.getDouble("h").toFloat())
    }
}
