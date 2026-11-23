package lab711.vordcockpit

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class AggiornamentoTest {
    @Test
    fun versioni() {
        assertTrue(Aggiornamento.piuNuova("v0.3.1", "0.3.0"))
        assertFalse(Aggiornamento.piuNuova("v0.3.0", "0.3.0"))
        assertFalse(Aggiornamento.piuNuova("v0.2.9", "0.3.0"))
        assertTrue(Aggiornamento.piuNuova("v1.0", "0.9.9"))
        assertFalse(Aggiornamento.piuNuova("prova", "0.1.0"))
    }

    @Test
    fun impronte() {
        val h = "ab".repeat(32)
        val sums = "$h  VordCockpit.apk\n${"cd".repeat(32)}  VordCockpit.exe\n"
        assertEquals(h, Aggiornamento.improntaDi(sums, "VordCockpit.apk"))
        assertNull(Aggiornamento.improntaDi(sums, "altro"))
    }
}
