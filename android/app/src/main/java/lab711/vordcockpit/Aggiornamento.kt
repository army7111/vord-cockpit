package lab711.vordcockpit

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.provider.Settings
import androidx.core.content.FileProvider
import org.json.JSONObject
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest

// Aggiornamento dell'app (scelte dell'utente del 23/11): all'apertura si guarda l'ultima Release di GitHub; se è più
// nuova compare la fascia «Aggiorna». Il tocco scarica l'APK, ne controlla l'impronta (SHA256SUMS della Release) e
// apre l'installazione di Android, che chiede l'ultima conferma.

object Aggiornamento {
    const val REPO = "army7111/vord-cockpit"
    private const val APK = "VordCockpit.apk"
    private const val IMPRONTE = "SHA256SUMS"

    data class Nuova(val versione: String, val apk: String, val impronte: String)

    /** «v0.3.1» → [0, 3, 1]; null se non è una versione */
    fun numeri(s: String): List<Int>? {
        val t = s.trim().removePrefix("v")
        if (t.isEmpty()) return null
        return t.split(".").map { it.toIntOrNull() ?: return null }
    }

    fun piuNuova(a: String, b: String): Boolean {
        val x = numeri(a) ?: return false
        val y = numeri(b) ?: return false
        for (i in 0 until maxOf(x.size, y.size)) {
            val p = x.getOrElse(i) { 0 }
            val q = y.getOrElse(i) { 0 }
            if (p != q) return p > q
        }
        return false
    }

    fun improntaDi(sums: String, nome: String): String? = sums.lineSequence()
        .map { it.trim().split(Regex("\\s+")) }
        .firstOrNull { it.size == 2 && it[1].removePrefix("*") == nome && it[0].length == 64 }
        ?.get(0)?.lowercase()

    private fun leggi(url: String, max: Int = 64 shl 20): ByteArray {
        val c = URL(url).openConnection() as HttpURLConnection
        c.connectTimeout = 8000
        c.readTimeout = 30000
        c.setRequestProperty("User-Agent", "VordCockpit-Android")
        c.instanceFollowRedirects = true
        try {
            if (c.responseCode != 200) throw IllegalStateException("$url: ${c.responseCode}")
            val b = c.inputStream.readBytes()
            if (b.size > max) throw IllegalStateException("file troppo grande")
            return b
        } finally {
            c.disconnect()
        }
    }

    /** la Release più nuova di questa app, o null (anche se GitHub non risponde) */
    fun controlla(versioneApp: String): Nuova? = try {
        val j = JSONObject(String(leggi("https://api.github.com/repos/$REPO/releases/latest", 1 shl 20)))
        val tag = j.getString("tag_name")
        if (!piuNuova(tag, versioneApp)) null else {
            val a = j.getJSONArray("assets")
            val url = (0 until a.length()).associate { a.getJSONObject(it).getString("name") to a.getJSONObject(it).getString("browser_download_url") }
            val apk = url[APK]
            val sums = url[IMPRONTE]
            if (apk == null || sums == null) null else Nuova(tag.removePrefix("v"), apk, sums)
        }
    } catch (e: Exception) {
        null
    }

    /** scarica e controlla l'APK; il file pronto da installare */
    fun scarica(ctx: Context, n: Nuova): File {
        val sums = String(leggi(n.impronte, 1 shl 16))
        val atteso = improntaDi(sums, APK) ?: throw IllegalStateException("impronta mancante nella Release")
        val b = leggi(n.apk)
        val h = MessageDigest.getInstance("SHA-256").digest(b).joinToString("") { "%02x".format(it) }
        if (h != atteso) throw IllegalStateException("impronta sbagliata: file scartato")
        val dir = File(ctx.cacheDir, "aggiornamenti").apply { mkdirs() }
        val f = File(dir, APK)
        f.writeBytes(b)
        return f
    }

    /** apre l'installazione di Android (prima, se serve, il permesso di installare app da Vord Cockpit) */
    fun installa(ctx: Context, f: File): Boolean {
        if (!ctx.packageManager.canRequestPackageInstalls()) {
            ctx.startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:${ctx.packageName}"))
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
            return false
        }
        val uri = FileProvider.getUriForFile(ctx, "${ctx.packageName}.file", f)
        ctx.startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(uri, "application/vnd.android.package-archive")
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK))
        return true
    }
}
