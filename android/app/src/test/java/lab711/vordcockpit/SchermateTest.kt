package lab711.vordcockpit

import android.graphics.Bitmap
import android.graphics.Canvas
import android.view.View
import androidx.test.core.app.ApplicationProvider
import org.json.JSONObject
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import java.io.File

// Disegna le schermate (senza video: gli schermi restano neri) per guardarle prima di provarle sul tablet:
// app/build/schermate/*.png
@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = [34])
class SchermateTest {
    private fun config(): Configurazione {
        val p = JSONObject(File("../../agent/profili/A-10C_2.json").readText())
        p.put("schermi", org.json.JSONArray(
            """[{"nome":"LEFT_MFCD","x":0,"y":0,"w":950,"h":950},{"nome":"RIGHT_MFCD","x":960,"y":0,"w":950,"h":950}]"""))
        p.put("video_w", 1910).put("video_h", 950)
        return Configurazione.da(p)
    }

    private fun disegna(nome: String, w: Int, h: Int, modo: Modo, scheda: Int, premi: List<Pair<String, String>> = emptyList()) {
        val v = PannelloView(ApplicationProvider.getApplicationContext())
        v.config = config()
        v.modo = modo
        v.measure(View.MeasureSpec.makeMeasureSpec(w, View.MeasureSpec.EXACTLY), View.MeasureSpec.makeMeasureSpec(h, View.MeasureSpec.EXACTLY))
        v.layout(0, 0, w, h)
        if (scheda > 0) {
            // tocco sulla scheda
            val e = android.view.MotionEvent.obtain(0, 0, android.view.MotionEvent.ACTION_DOWN, 10f + scheda * 150f * v.resources.displayMetrics.density, 10f, 0)
            v.onTouchEvent(e)
        }
        for ((pn, t) in premi) v.premiPerProva(pn, t)
        val b = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
        val c = Canvas(b)
        c.drawColor(0xFF000000.toInt())
        v.draw(c)
        File("build/schermate").mkdirs()
        File("build/schermate/$nome.png").outputStream().use { b.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test
    @Config(sdk = [34], qualifiers = "w1280dp-h800dp-xhdpi")
    fun tablet() {
        disegna("tab-affiancati-mfd", 2560, 1600, Modo.AFFIANCATI, 0, listOf("MFCD_SX" to "OSB3", "MFCD_DX" to "BRT_SU"))
        disegna("tab-affiancati-cdu", 2560, 1600, Modo.AFFIANCATI, 1, listOf("CDU" to "N"))
    }

    @Test
    @Config(sdk = [34], qualifiers = "w840dp-h756dp-xxhdpi")
    fun fold() {
        disegna("fold-singolo-mfd", 2184, 1968, Modo.SINGOLO, 0)
        disegna("fold-singolo-cdu", 2184, 1968, Modo.SINGOLO, 2)
    }
}
