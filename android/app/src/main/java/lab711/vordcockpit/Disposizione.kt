package lab711.vordcockpit

import kotlin.math.min

// Le due disposizioni (scelte dell'utente del 22/11):
//   SINGOLO     un pannello per scheda (MFD sx, MFD dx, CDU): Fold aperto, telefono
//   AFFIANCATI  una scheda «MFD» con tutti gli MFD affiancati + una scheda per ogni tastiera (CDU/UFC): tablet largo
// Schede in alto, sempre (niente scorrimento: premendo gli OSB non si cambia pagina per sbaglio).

enum class Modo { SINGOLO, AFFIANCATI }

data class Scheda(val titolo: String, val pannelli: List<Pannello>)

data class Posato(val pannello: Pannello, val r: Rett) {
    val schermo get() = r.dentro(pannello.schermoRett)
    fun tasto(t: Tasto) = r.dentro(t.r)
}

object Disposizione {
    /**
     * scelta automatica: AFFIANCATI se lo schermo è largo (almeno 600 dp sul lato corto e rapporto ≥ 1,45) e messo
     * in orizzontale; in verticale un pannello per scheda, così gli schermi alti come l'ABRIS riempiono il tablet
     * (scelta dell'utente del 23/11)
     */
    fun automatica(larg: Int, alt: Int, densita: Float): Modo {
        if (alt > larg) return Modo.SINGOLO
        val corto = min(larg, alt) / densita
        val rapporto = maxOf(larg, alt).toFloat() / min(larg, alt)
        return if (corto >= 600 && rapporto >= 1.45f) Modo.AFFIANCATI else Modo.SINGOLO
    }

    fun schede(pannelli: List<Pannello>, modo: Modo): List<Scheda> = when (modo) {
        Modo.SINGOLO -> pannelli.map { Scheda(it.titolo, listOf(it)) }
        Modo.AFFIANCATI -> {
            val mfd = pannelli.filter { it.tipo == "mfd" }
            val altri = pannelli.filter { it.tipo != "mfd" }
            (if (mfd.isNotEmpty()) listOf(Scheda("MFD", mfd)) else emptyList()) + altri.map { Scheda(it.titolo, listOf(it)) }
        }
    }

    /**
     * I pannelli della scheda nell'area (x0, y0, larg, alt), in fila o in colonna (quella che li fa più grandi),
     * centrati, con un margine fra l'uno e l'altro.
     */
    fun posa(scheda: Scheda, x0: Float, y0: Float, larg: Float, alt: Float, margine: Float): List<Posato> {
        val pp = scheda.pannelli
        if (pp.isEmpty() || larg <= 0 || alt <= 0) return emptyList()
        val n = pp.size
        // in fila: stessa altezza h, larghezze h*aspetto
        val sommaAsp = pp.sumOf { it.aspetto.toDouble() }.toFloat()
        val hFila = min((larg - margine * (n + 1)) / sommaAsp, alt - 2 * margine)
        // in colonna: stessa larghezza w, altezze w/aspetto
        val sommaInv = pp.sumOf { 1.0 / it.aspetto }.toFloat()
        val wCol = min((alt - margine * (n + 1)) / sommaInv, larg - 2 * margine)
        val areaFila = hFila * hFila * sommaAsp
        val areaCol = wCol * wCol * sommaInv
        val out = mutableListOf<Posato>()
        if (areaFila >= areaCol) {
            val tot = hFila * sommaAsp + margine * (n - 1)
            var x = x0 + (larg - tot) / 2
            val y = y0 + (alt - hFila) / 2
            for (p in pp) {
                val w = hFila * p.aspetto
                out += Posato(p, Rett(x, y, w, hFila))
                x += w + margine
            }
        } else {
            val tot = wCol * sommaInv + margine * (n - 1)
            var y = y0 + (alt - tot) / 2
            val x = x0 + (larg - wCol) / 2
            for (p in pp) {
                val h = wCol / p.aspetto
                out += Posato(p, Rett(x, y, wCol, h))
                y += h + margine
            }
        }
        return out
    }
}
