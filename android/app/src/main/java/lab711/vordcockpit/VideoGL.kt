package lab711.vordcockpit

import android.content.Context
import android.graphics.SurfaceTexture
import android.opengl.GLES11Ext
import android.opengl.GLES20
import android.opengl.GLSurfaceView
import android.view.Surface
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.nio.FloatBuffer
import javax.microedition.khronos.egl.EGLConfig
import javax.microedition.khronos.opengles.GL10

// Un solo video (tutti gli schermi dell'aereo affiancati), disegnato a pezzi: ogni schermo va nel suo riquadro
// della disposizione. Si ridisegna solo quando arriva un fotogramma nuovo o cambia la disposizione.

/** un pezzo del video (sorgente in pixel del video) da disegnare in un riquadro (destinazione in pixel della vista) */
data class Finestra(val sorgente: Rett, val destinazione: Rett)

class VideoGL(context: Context, private val pronta: (Surface) -> Unit) : GLSurfaceView(context), GLSurfaceView.Renderer {
    @Volatile var finestre: List<Finestra> = emptyList()
        set(v) { field = v; requestRender() }
    @Volatile var videoW = 1
    @Volatile var videoH = 1

    private var tex = 0
    private var st: SurfaceTexture? = null
    private var prog = 0
    private val matrice = FloatArray(16)
    private var vw = 1
    private var vh = 1
    private val vertici: FloatBuffer = ByteBuffer.allocateDirect(16 * 4).order(ByteOrder.nativeOrder()).asFloatBuffer()

    init {
        setEGLContextClientVersion(2)
        setRenderer(this)
        renderMode = RENDERMODE_WHEN_DIRTY
    }

    override fun onSurfaceCreated(gl: GL10?, config: EGLConfig?) {
        val t = IntArray(1)
        GLES20.glGenTextures(1, t, 0)
        tex = t[0]
        GLES20.glBindTexture(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, tex)
        GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_MIN_FILTER, GLES20.GL_LINEAR)
        GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_MAG_FILTER, GLES20.GL_LINEAR)
        GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_WRAP_S, GLES20.GL_CLAMP_TO_EDGE)
        GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_WRAP_T, GLES20.GL_CLAMP_TO_EDGE)
        prog = programma(
            """
            attribute vec2 pos; attribute vec2 uv; uniform mat4 m; varying vec2 v;
            void main() { gl_Position = vec4(pos, 0.0, 1.0); v = (m * vec4(uv, 0.0, 1.0)).xy; }
            """,
            """
            #extension GL_OES_EGL_image_external : require
            precision mediump float; uniform samplerExternalOES t; varying vec2 v;
            void main() { gl_FragColor = texture2D(t, v); }
            """,
        )
        val s = SurfaceTexture(tex)
        s.setOnFrameAvailableListener { requestRender() }
        st = s
        pronta(Surface(s))
    }

    override fun onSurfaceChanged(gl: GL10?, width: Int, height: Int) {
        vw = width; vh = height
        GLES20.glViewport(0, 0, width, height)
    }

    override fun onDrawFrame(gl: GL10?) {
        st?.updateTexImage()
        st?.getTransformMatrix(matrice)
        GLES20.glClearColor(0f, 0f, 0f, 1f)
        GLES20.glClear(GLES20.GL_COLOR_BUFFER_BIT)
        GLES20.glUseProgram(prog)
        val aPos = GLES20.glGetAttribLocation(prog, "pos")
        val aUv = GLES20.glGetAttribLocation(prog, "uv")
        GLES20.glUniformMatrix4fv(GLES20.glGetUniformLocation(prog, "m"), 1, false, matrice, 0)
        GLES20.glActiveTexture(GLES20.GL_TEXTURE0)
        GLES20.glBindTexture(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, tex)
        for (f in finestre) {
            val d = f.destinazione
            val s = f.sorgente
            // destinazione in coordinate GL (-1..1, y in su); sorgente in coordinate della texture (0..1, y in su)
            val x0 = d.x / vw * 2 - 1; val x1 = d.dx / vw * 2 - 1
            val y0 = 1 - d.giu / vh * 2; val y1 = 1 - d.y / vh * 2
            val u0 = s.x / videoW; val u1 = s.dx / videoW
            val v0 = 1 - s.giu / videoH; val v1 = 1 - s.y / videoH
            vertici.clear()
            vertici.put(floatArrayOf(x0, y0, u0, v0, x1, y0, u1, v0, x0, y1, u0, v1, x1, y1, u1, v1))
            vertici.position(0)
            GLES20.glVertexAttribPointer(aPos, 2, GLES20.GL_FLOAT, false, 16, vertici)
            GLES20.glEnableVertexAttribArray(aPos)
            vertici.position(2)
            GLES20.glVertexAttribPointer(aUv, 2, GLES20.GL_FLOAT, false, 16, vertici)
            GLES20.glEnableVertexAttribArray(aUv)
            GLES20.glDrawArrays(GLES20.GL_TRIANGLE_STRIP, 0, 4)
        }
    }

    private fun programma(vs: String, fs: String): Int {
        fun shader(tipo: Int, src: String): Int {
            val s = GLES20.glCreateShader(tipo)
            GLES20.glShaderSource(s, src)
            GLES20.glCompileShader(s)
            return s
        }
        val p = GLES20.glCreateProgram()
        GLES20.glAttachShader(p, shader(GLES20.GL_VERTEX_SHADER, vs))
        GLES20.glAttachShader(p, shader(GLES20.GL_FRAGMENT_SHADER, fs))
        GLES20.glLinkProgram(p)
        return p
    }
}
