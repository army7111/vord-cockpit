package lab711.vordcockpit

import android.app.AlertDialog
import android.content.Context
import android.os.Build
import android.os.Bundle
import android.view.Gravity
import android.view.Surface
import android.view.View
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.WindowManager
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.ComponentActivity
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import kotlin.concurrent.thread

// Vord Cockpit: la prima volta si inquadra il QR dell'agent sul PC; poi l'app si collega da sola (cavo USB o Wi-Fi)
// e mostra gli schermi e i pulsanti dell'aereo. Schermo sempre acceso e a tutto schermo mentre gira.

class MainActivity : ComponentActivity() {
    private val pref by lazy { getSharedPreferences("vord", Context.MODE_PRIVATE) }
    private var collegamento: Collegamento? = null
    private var decoder: Decoder? = null
    private var video: VideoGL? = null
    private var pannelli: PannelloView? = null
    private var surface: Surface? = null
    @Volatile private var ultimaConfig: Configurazione? = null
    @Volatile private var nuova: Aggiornamento.Nuova? = null
    private var fascia: View? = null

    private val scansione = registerForActivityResult(ScanContract()) { r ->
        val a = r.contents?.let { Abbinamento.da(it) }
        if (a != null) {
            pref.edit().putString("abbinamento", a.json()).apply()
            avvia()
        } else if (r.contents != null) {
            mostraAbbina("Questo QR non è di Vord Cockpit. Inquadra quello nella finestra dell'agent sul PC.")
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        if (Build.VERSION.SDK_INT >= 30) window.attributes.layoutInDisplayCutoutMode =
            WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
        tuttoSchermo()
        avvia()
        // aggiornamento: si guarda una volta all'apertura (la fascia compare sopra a qualunque schermata)
        val mia = packageManager.getPackageInfo(packageName, 0).versionName ?: "0"
        thread(name = "aggiornamento", isDaemon = true) {
            Aggiornamento.controlla(mia)?.let { n -> runOnUiThread { nuova = n; mostraFascia() } }
        }
    }

    /** fascia «C'è la versione X — Aggiorna» in alto, sopra la schermata attuale */
    private fun mostraFascia() {
        val n = nuova ?: return
        fascia?.let { (it.parent as? android.view.ViewGroup)?.removeView(it) }
        val d = resources.displayMetrics.density
        val l = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setBackgroundColor(0xF0162027.toInt())
            setPadding((16 * d).toInt(), (6 * d).toInt(), (8 * d).toInt(), (6 * d).toInt())
        }
        val testo = TextView(this).apply {
            text = "C'è la versione ${n.versione} di Vord Cockpit"
            textSize = 17f
            setTextColor(0xFFDDE4E8.toInt())
        }
        l.addView(testo, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f))
        val b = Button(this).apply {
            text = "Aggiorna"
            textSize = 17f
            isAllCaps = false
            setTextColor(0xFF0B1A12.toInt())
            background = android.graphics.drawable.GradientDrawable().apply { cornerRadius = 12 * d; setColor(0xFF7FE0A0.toInt()) }
            setPadding((18 * d).toInt(), (8 * d).toInt(), (18 * d).toInt(), (8 * d).toInt())
        }
        b.setOnClickListener {
            b.isEnabled = false
            testo.text = "Scarico la versione ${n.versione}…"
            thread(name = "scarica-aggiornamento", isDaemon = true) {
                val esito = try { Aggiornamento.scarica(this, n) } catch (e: Exception) { e }
                runOnUiThread {
                    if (esito is java.io.File) {
                        if (Aggiornamento.installa(this, esito)) testo.text = "Conferma l'installazione"
                        else testo.text = "Permetti a Vord Cockpit di installare app, poi tocca di nuovo Aggiorna"
                    } else testo.text = "Aggiornamento non riuscito: ${(esito as Exception).message}"
                    b.isEnabled = true
                }
            }
        }
        l.addView(b)
        addContentView(l, FrameLayout.LayoutParams(MATCH_PARENT, FrameLayout.LayoutParams.WRAP_CONTENT, Gravity.TOP))
        fascia = l
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) tuttoSchermo()
    }

    private fun tuttoSchermo() {
        val c = WindowInsetsControllerCompat(window, window.decorView)
        c.hide(WindowInsetsCompat.Type.systemBars())
        c.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
    }

    private fun avvia() {
        chiudi()
        val a = pref.getString("abbinamento", null)?.let { Abbinamento.da(it) }
        if (a == null) { mostraAbbina(null); return }
        val radice = FrameLayout(this)
        val pv = PannelloView(this)
        val vg = VideoGL(this) { s ->
            surface = s
            decoder?.chiudi() // la superficie GL rinasce dopo una pausa: decoder nuovo
            decoder = Decoder(s).also { d -> ultimaConfig?.let { d.dimensioni(it.videoW, it.videoH) } }
        }
        radice.addView(vg, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))
        radice.addView(pv, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))
        setContentView(radice)
        mostraFascia()
        video = vg; pannelli = pv
        pv.modo = modoScelto()
        pv.cambiataDisposizione = { f -> vg.finestre = f }
        pv.impostazioni = { menu() }
        val col = Collegamento(a, "${Build.MANUFACTURER} ${Build.MODEL}",
            stato = { s -> runOnUiThread { pv.stato = s } },
            config = { j ->
                val c = Configurazione.da(j)
                ultimaConfig = c
                vg.videoW = c.videoW; vg.videoH = c.videoH
                decoder?.dimensioni(c.videoW, c.videoH)
                runOnUiThread { pv.config = c; pv.stato = "" }
            },
            nal = { n -> decoder?.nal(n) })
        pv.tocco = { p, t, g -> col.tocco(p, t, g) }
        collegamento = col
        col.avvia()
    }

    // l'attività non rinasce quando il tablet ruota (configChanges): la disposizione automatica si rifà qui
    override fun onConfigurationChanged(nuova: android.content.res.Configuration) {
        super.onConfigurationChanged(nuova)
        val m = modoScelto()
        pannelli?.let { if (it.modo != m) it.modo = m }
    }

    /** disposizione: quella scelta a mano per questo dispositivo, o la automatica secondo lo schermo */
    private fun modoScelto(): Modo {
        pref.getString("modo", null)?.let { return Modo.valueOf(it) }
        val m = resources.displayMetrics
        return Disposizione.automatica(m.widthPixels, m.heightPixels, m.density)
    }

    private fun menu() {
        val auto = pref.getString("modo", null) == null
        val voci = arrayOf(
            (if (auto) "✓ " else "") + "Disposizione automatica",
            (if (!auto && modoScelto() == Modo.SINGOLO) "✓ " else "") + "Un MFD per pagina",
            (if (!auto && modoScelto() == Modo.AFFIANCATI) "✓ " else "") + "MFD affiancati",
            "Abbina un altro PC",
        )
        AlertDialog.Builder(this).setTitle("Vord Cockpit").setItems(voci) { _, i ->
            when (i) {
                0 -> pref.edit().remove("modo").apply()
                1 -> pref.edit().putString("modo", Modo.SINGOLO.name).apply()
                2 -> pref.edit().putString("modo", Modo.AFFIANCATI.name).apply()
                3 -> { chiudi(); mostraAbbina(null); return@setItems }
            }
            pannelli?.modo = modoScelto()
        }.setOnDismissListener { tuttoSchermo() }.show()
    }

    private fun mostraAbbina(avviso: String?) {
        chiudi()
        val l = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setBackgroundColor(0xFF1E2A33.toInt())
            val m = (32 * resources.displayMetrics.density).toInt()
            setPadding(m, m, m, m)
        }
        l.addView(TextView(this).apply {
            text = "Vord Cockpit"
            textSize = 36f
            typeface = android.graphics.Typeface.DEFAULT_BOLD
            setTextColor(0xFFDDE4E8.toInt())
            gravity = Gravity.CENTER
        })
        l.addView(TextView(this).apply {
            text = avviso ?: "1. Sul PC apri Vord Cockpit.\n2. Tocca il pulsante qui sotto e inquadra il QR che vedi sul PC.\n\n" +
                "Il tablet e il PC devono essere sulla stessa rete Wi-Fi, oppure collegati col cavo USB."
            textSize = 21f
            setLineSpacing(0f, 1.25f)
            setTextColor(0xFFC9D4DB.toInt())
            gravity = Gravity.CENTER
            setPadding(0, 32, 0, 32)
        })
        l.addView(Button(this).apply {
            text = "Inquadra il QR"
            textSize = 24f
            isAllCaps = false
            setTextColor(0xFF0B1A12.toInt())
            background = android.graphics.drawable.GradientDrawable().apply {
                cornerRadius = 18 * resources.displayMetrics.density
                setColor(0xFF7FE0A0.toInt())
            }
            val pd = (20 * resources.displayMetrics.density).toInt()
            setPadding(pd * 2, pd, pd * 2, pd)
            setOnClickListener {
                scansione.launch(ScanOptions().setDesiredBarcodeFormats(ScanOptions.QR_CODE)
                    .setPrompt("Inquadra il QR nella finestra dell'agent").setBeepEnabled(false).setOrientationLocked(false))
            }
        })
        if (pref.contains("abbinamento")) l.addView(Button(this).apply {
            text = "Torna al PC di prima"
            textSize = 18f
            isAllCaps = false
            setBackgroundColor(0x00000000)
            setTextColor(0xFF9FB2BF.toInt())
            setOnClickListener { avvia() }
        })
        setContentView(l)
        mostraFascia()
    }

    private fun chiudi() {
        collegamento?.ferma(); collegamento = null
        decoder?.chiudi(); decoder = null
        video = null; pannelli = null
    }

    override fun onPause() {
        super.onPause()
        video?.onPause()
    }

    override fun onResume() {
        super.onResume()
        video?.onResume()
    }

    override fun onDestroy() {
        chiudi()
        super.onDestroy()
    }
}
