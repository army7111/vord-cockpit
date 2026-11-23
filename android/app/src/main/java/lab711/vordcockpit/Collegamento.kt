package lab711.vordcockpit

import android.util.Log
import org.json.JSONObject
import java.io.BufferedInputStream
import java.io.DataInputStream
import java.io.OutputStream
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.Inet4Address
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.NetworkInterface
import java.net.Socket
import java.util.concurrent.Executors
import kotlin.concurrent.thread

// Il collegamento con l'agent (protocollo in proto/proto.go del repository):
//  - cerca il PC: broadcast UDP «VORD?» su tutte le reti (Wi-Fi e cavo USB col tethering), poi gli indirizzi del QR
//  - TCP: riga JSON di saluto col token, poi messaggi «tipo + lunghezza + dati» (1 = JSON, 2 = NAL H.264)
//  - i tocchi tornano come righe JSON
// Se cade, riprova da solo ogni secondo.

data class Abbinamento(val id: String, val nome: String, val ip: List<String>, val porta: Int, val token: String) {
    fun json(): String = JSONObject().put("vord", 1).put("id", id).put("nome", nome)
        .put("ip", org.json.JSONArray(ip)).put("porta", porta).put("token", token).toString()

    companion object {
        fun da(s: String): Abbinamento? = try {
            val j = JSONObject(s)
            if (j.optInt("vord") != 1) null else {
                val a = j.getJSONArray("ip")
                Abbinamento(j.getString("id"), j.optString("nome"), (0 until a.length()).map { a.getString(it) },
                    j.optInt("porta", 47110), j.getString("token"))
            }
        } catch (e: Exception) { null }
    }
}

class Collegamento(
    private val abb: Abbinamento,
    private val nomeDispositivo: String,
    private val stato: (String) -> Unit,
    private val config: (JSONObject) -> Unit,
    private val nal: (ByteArray) -> Unit,
) {
    @Volatile private var attivo = true
    @Volatile private var sock: Socket? = null
    @Volatile private var uscita: OutputStream? = null
    private val scrittore = Executors.newSingleThreadExecutor()

    fun avvia() {
        thread(name = "collegamento", isDaemon = true) { giro() }
    }

    fun ferma() {
        attivo = false
        try { sock?.close() } catch (_: Exception) {}
        scrittore.shutdownNow()
    }

    fun tocco(pannello: String, tasto: String, giu: Boolean) {
        val riga = (JSONObject().put("pannello", pannello).put("tasto", tasto).put("giu", giu).toString() + "\n").toByteArray()
        try {
            scrittore.execute {
                try { uscita?.let { it.write(riga); it.flush() } } catch (_: Exception) {}
            }
        } catch (_: Exception) {}
    }

    private fun giro() {
        while (attivo) {
            stato("Cerco ${abb.nome.ifEmpty { "il PC" }}…")
            val candidati = (cerca() + abb.ip).distinct()
            var collegato = false
            for (ip in candidati) {
                if (!attivo) return
                try {
                    val s = Socket()
                    s.tcpNoDelay = true
                    s.connect(InetSocketAddress(ip, abb.porta), 2000)
                    // il video arriva sempre (60 fotogrammi al secondo): 3 secondi di silenzio = collegamento morto
                    // (dopo un intoppo del Wi-Fi la chiusura dall'altra parte può non arrivare mai)
                    s.soTimeout = 3000
                    s.keepAlive = true
                    sock = s
                    collegato = true
                    stato("Collegato a ${abb.nome.ifEmpty { ip }}")
                    sessione(s)
                } catch (e: Exception) {
                    Log.i("vord", "collegamento $ip: ${e.message}")
                } finally {
                    try { sock?.close() } catch (_: Exception) {}
                    sock = null; uscita = null
                }
                if (collegato) break
            }
            if (attivo) {
                if (collegato) stato("Ricollego…")
                Thread.sleep(if (collegato) 300 else 1000)
            }
        }
    }

    private fun sessione(s: Socket) {
        val out = s.getOutputStream()
        val ciao = JSONObject().put("ciao", 1).put("token", abb.token).put("nome", nomeDispositivo).toString() + "\n"
        out.write(ciao.toByteArray()); out.flush()
        uscita = out
        val inp = DataInputStream(BufferedInputStream(s.getInputStream(), 1 shl 18))
        while (attivo) {
            val tipo = inp.readUnsignedByte()
            val n = inp.readInt()
            if (n < 0 || n > (8 shl 20)) throw IllegalStateException("messaggio troppo grande")
            val b = ByteArray(n)
            inp.readFully(b)
            when (tipo) {
                1 -> {
                    val j = JSONObject(String(b))
                    when (j.optString("tipo")) {
                        "config" -> config(j)
                        "errore" -> stato(j.optString("testo"))
                    }
                }
                2 -> nal(b)
            }
        }
    }

    /** broadcast «VORD?» su ogni rete; gli agent con il nostro id rispondono entro poco */
    private fun cerca(): List<String> {
        val trovati = mutableListOf<String>()
        try {
            DatagramSocket().use { u ->
                u.broadcast = true
                u.soTimeout = 300
                val dom = "VORD?".toByteArray()
                val dest = mutableSetOf<InetAddress>(InetAddress.getByName("255.255.255.255"))
                for (ni in NetworkInterface.getNetworkInterfaces()) {
                    if (!ni.isUp || ni.isLoopback) continue
                    for (ia in ni.interfaceAddresses) if (ia.address is Inet4Address) ia.broadcast?.let { dest += it }
                }
                for (d in dest) try { u.send(DatagramPacket(dom, dom.size, d, 47112)) } catch (_: Exception) {}
                val buf = ByteArray(512)
                val fine = System.currentTimeMillis() + 700
                while (System.currentTimeMillis() < fine) {
                    try {
                        val p = DatagramPacket(buf, buf.size)
                        u.receive(p)
                        val j = JSONObject(String(p.data, 0, p.length))
                        if (j.optString("id") == abb.id) trovati += p.address.hostAddress ?: continue
                    } catch (_: java.net.SocketTimeoutException) {
                    } catch (_: Exception) {}
                }
            }
        } catch (e: Exception) {
            Log.i("vord", "ricerca: ${e.message}")
        }
        return trovati
    }
}
