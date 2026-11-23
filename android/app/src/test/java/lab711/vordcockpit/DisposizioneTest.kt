package lab711.vordcockpit

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class DisposizioneTest {
    private fun configA10(): Configurazione {
        // il profilo vero dell'agent, con gli schermi come li mette l'agent nel video
        val p = JSONObject(File("../../agent/profili/A-10C_2.json").readText())
        p.put("schermi", org.json.JSONArray(
            """[{"nome":"LEFT_MFCD","x":0,"y":0,"w":950,"h":950},{"nome":"RIGHT_MFCD","x":960,"y":0,"w":950,"h":950}]"""))
        p.put("video_w", 1910).put("video_h", 950)
        return Configurazione.da(p)
    }

    @Test
    fun scelta_automatica() {
        assertEquals(Modo.AFFIANCATI, Disposizione.automatica(2560, 1600, 2f))   // Tab S9 FE+
        assertEquals(Modo.SINGOLO, Disposizione.automatica(2184, 1968, 2.6f))    // Fold aperto, quasi quadrato
        assertEquals(Modo.SINGOLO, Disposizione.automatica(2400, 1080, 2.6f))    // telefono
    }

    @Test
    fun schede_delle_due_disposizioni() {
        val c = configA10()
        assertEquals(listOf("MFD sx", "MFD dx", "CDU"), Disposizione.schede(c.pannelli, Modo.SINGOLO).map { it.titolo })
        val a = Disposizione.schede(c.pannelli, Modo.AFFIANCATI)
        assertEquals(listOf("MFD", "CDU"), a.map { it.titolo })
        assertEquals(2, a[0].pannelli.size)
    }

    @Test
    fun affiancati_in_orizzontale_e_in_colonna_in_verticale() {
        val c = configA10()
        val s = Disposizione.schede(c.pannelli, Modo.AFFIANCATI)[0]
        val oriz = Disposizione.posa(s, 0f, 100f, 2560f, 1500f, 10f)
        assertTrue(oriz[1].r.x > oriz[0].r.dx)         // uno accanto all'altro
        assertTrue(oriz.all { it.r.giu <= 1600.5f && it.r.dx <= 2560.5f })
        val vert = Disposizione.posa(s, 0f, 100f, 1600f, 2460f, 10f)
        assertTrue(vert[1].r.y > vert[0].r.giu)        // uno sopra l'altro
        assertEquals(vert[0].pannello.aspetto, vert[0].r.w / vert[0].r.h, 0.01f) // le proporzioni della cornice restano
    }

    @Test
    fun cdu_con_tutti_i_tasti() {
        val cdu = configA10().pannelli.first { it.nome == "CDU" }
        assertEquals(null, cdu.schermo)
        assertTrue(cdu.tasti.any { it.id == "LSK3L" } && cdu.tasti.any { it.id == "Z" } && cdu.tasti.any { it.id == "BARRA" })
        assertTrue(cdu.tasti.all { it.r.x >= 0 && it.r.dx <= 1.001f && it.r.y >= 0 && it.r.giu <= 1.001f })
    }
}
