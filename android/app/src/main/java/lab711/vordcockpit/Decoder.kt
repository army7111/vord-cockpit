package lab711.vordcockpit

import android.media.MediaCodec
import android.media.MediaFormat
import android.util.Log
import android.view.Surface
import java.nio.ByteBuffer
import kotlin.concurrent.thread

// Decoder H.264 hardware a bassa latenza: le NAL arrivano una per una (con il codice d'inizio); SPS e PPS
// configurano il decoder, ogni fotogramma va subito sulla Surface (la texture OpenGL che disegna gli schermi).

class Decoder(private val surface: Surface) {
    private var codec: MediaCodec? = null
    private var sps: ByteArray? = null
    private var pps: ByteArray? = null
    private var larg = 0
    private var alt = 0
    private var pts = 0L
    @Volatile private var vivo = true
    var fotogrammi = 0L; private set

    fun dimensioni(w: Int, h: Int) {
        if (w != larg || h != alt) {
            larg = w; alt = h
            chiudiCodec()
        }
    }

    @Synchronized
    fun nal(n: ByteArray) {
        if (n.size < 5 || !vivo) return
        when (n[4].toInt() and 0x1f) {
            7 -> { if (sps == null || !sps.contentEquals(n)) { sps = n; chiudiCodec() }; return }
            8 -> { if (pps == null || !pps.contentEquals(n)) { pps = n; chiudiCodec() }; return }
            9, 6 -> return // AUD, SEI
        }
        val c = codec ?: apri() ?: return
        try {
            val i = c.dequeueInputBuffer(20_000)
            if (i < 0) return // decoder pieno: si perde il fotogramma, il prossimo intero rimette a posto
            val b = c.getInputBuffer(i)!!
            b.clear(); b.put(n)
            pts += 16_666
            c.queueInputBuffer(i, 0, n.size, pts, 0)
        } catch (e: Exception) {
            Log.w("vord", "decoder: ${e.message}")
            chiudiCodec()
        }
    }

    private fun apri(): MediaCodec? {
        val s = sps ?: return null
        val p = pps ?: return null
        if (larg <= 0 || alt <= 0) return null
        return try {
            val f = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, larg, alt)
            f.setByteBuffer("csd-0", ByteBuffer.wrap(s))
            f.setByteBuffer("csd-1", ByteBuffer.wrap(p))
            f.setInteger(MediaFormat.KEY_LOW_LATENCY, 1)
            f.setInteger(MediaFormat.KEY_PRIORITY, 0) // tempo reale
            val c = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_VIDEO_AVC)
            c.configure(f, surface, null, 0)
            c.start()
            codec = c
            thread(name = "decoder-uscita", isDaemon = true) { uscita(c) }
            c
        } catch (e: Exception) {
            Log.w("vord", "decoder non aperto: ${e.message}")
            null
        }
    }

    private fun uscita(c: MediaCodec) {
        val info = MediaCodec.BufferInfo()
        while (vivo && codec === c) {
            try {
                val o = c.dequeueOutputBuffer(info, 20_000)
                if (o >= 0) {
                    c.releaseOutputBuffer(o, true) // subito sullo schermo
                    fotogrammi++
                }
            } catch (_: Exception) {
                return
            }
        }
    }

    @Synchronized
    private fun chiudiCodec() {
        val c = codec ?: return
        codec = null
        try { c.stop() } catch (_: Exception) {}
        try { c.release() } catch (_: Exception) {}
    }

    fun chiudi() {
        vivo = false
        chiudiCodec()
    }
}
