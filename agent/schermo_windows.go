//go:build windows

package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Il monitor virtuale (Virtual Display Driver, MttVDD): acceso quando parte l'agent, messo sotto il monitor
// principale, spento all'uscita (così fuori dal gioco nessuna finestra finisce su uno schermo che non si vede).

const idHardwareVDD = `Root\MttVDD`

var (
	user32                      = windows.NewLazySystemDLL("user32.dll")
	procEnumDisplayDevices      = user32.NewProc("EnumDisplayDevicesW")
	procEnumDisplaySettings     = user32.NewProc("EnumDisplaySettingsW")
	procChangeDisplaySettingsEx = user32.NewProc("ChangeDisplaySettingsExW")
	procGetSystemMetrics        = user32.NewProc("GetSystemMetrics")
	procSetDpiContext           = user32.NewProc("SetProcessDpiAwarenessContext")
	dxgi                        = windows.NewLazySystemDLL("dxgi.dll")
	procCreateDXGIFactory1      = dxgi.NewProc("CreateDXGIFactory1")
)

type displayDevice struct {
	cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type devMode struct {
	DeviceName                                                                                     [32]uint16
	SpecVersion                                                                                    uint16
	DriverVersion                                                                                  uint16
	Size                                                                                           uint16
	DriverExtra                                                                                    uint16
	Fields                                                                                         uint32
	PositionX                                                                                      int32
	PositionY                                                                                      int32
	DisplayOrientation                                                                             uint32
	DisplayFixedOutput                                                                             uint32
	Color                                                                                          int16
	Duplex                                                                                         int16
	YResolution                                                                                    int16
	TTOption                                                                                       int16
	Collate                                                                                        int16
	FormName                                                                                       [32]uint16
	LogPixels                                                                                      uint16
	BitsPerPel                                                                                     uint32
	PelsWidth                                                                                      uint32
	PelsHeight                                                                                     uint32
	DisplayFlags                                                                                   uint32
	DisplayFrequency                                                                               uint32
	ICMMethod, ICMIntent, MediaType, DitherType, Reserved1, Reserved2, PanningWidth, PanningHeight uint32
}

func init() {
	// pixel veri anche con il ridimensionamento di Windows (125%, 150%...)
	procSetDpiContext.Call(^uintptr(3) + 1) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
}

func powershell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	nascondiFinestra(cmd)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func accendiMonitorVirtuale(acceso bool) error {
	verbo := "Disable-PnpDevice"
	if acceso {
		verbo = "Enable-PnpDevice"
	}
	out, err := powershell(fmt.Sprintf(`$d = Get-PnpDevice -Class Display | Where-Object { $_.HardwareID -contains '%s' }; `+
		`if (-not $d) { 'MANCA'; exit 0 }; $d | %s -Confirm:$false; 'ok'`, idHardwareVDD, verbo))
	if err != nil {
		return fmt.Errorf("monitor virtuale: %v %s", err, out)
	}
	if strings.Contains(out, "MANCA") {
		return fmt.Errorf("il monitor virtuale (Virtual Display Driver) non è installato")
	}
	return nil
}

// schermoVirtuale: il nome GDI (\\.\DISPLAYn) del monitor virtuale, se acceso
func schermoVirtuale() string {
	for i := uint32(0); ; i++ {
		var d displayDevice
		d.cb = uint32(unsafe.Sizeof(d))
		r, _, _ := procEnumDisplayDevices.Call(0, uintptr(i), uintptr(unsafe.Pointer(&d)), 0)
		if r == 0 {
			return ""
		}
		const attivo = 1 // DISPLAY_DEVICE_ATTACHED_TO_DESKTOP
		if d.StateFlags&attivo != 0 && strings.Contains(windows.UTF16ToString(d.DeviceString[:]), "Virtual Display Driver") {
			return windows.UTF16ToString(d.DeviceName[:])
		}
	}
}

func dimensioniPrincipale() (int, int) {
	w, _, _ := procGetSystemMetrics.Call(0) // SM_CXSCREEN
	h, _, _ := procGetSystemMetrics.Call(1)
	return int(w), int(h)
}

// mettiSotto: il monitor nome a (x, y) del desktop
func mettiSotto(nome string, x, y int) error {
	n, _ := windows.UTF16PtrFromString(nome)
	var d devMode
	d.Size = uint16(unsafe.Sizeof(d))
	if r, _, _ := procEnumDisplaySettings.Call(uintptr(unsafe.Pointer(n)), ^uintptr(0), uintptr(unsafe.Pointer(&d))); r == 0 {
		return fmt.Errorf("impostazioni di %s non leggibili", nome)
	}
	if int(d.PositionX) == x && int(d.PositionY) == y {
		return nil
	}
	d.PositionX, d.PositionY, d.Fields = int32(x), int32(y), 0x20 // DM_POSITION
	const aggiornaRegistro, nonApplicare = 0x1, 0x10000000
	if r, _, _ := procChangeDisplaySettingsEx.Call(uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(&d)), 0,
		aggiornaRegistro|nonApplicare, 0); int32(r) != 0 {
		return fmt.Errorf("spostamento di %s rifiutato (%d)", nome, int32(r))
	}
	if r, _, _ := procChangeDisplaySettingsEx.Call(0, 0, 0, 0, 0); int32(r) != 0 {
		return fmt.Errorf("applicazione della disposizione rifiutata (%d)", int32(r))
	}
	return nil
}

// --- DXGI: quale adattatore e quale uscita sono il monitor virtuale (per ddagrab) ---

type comObj struct{ vt *[64]uintptr }

func (o *comObj) call(i int, a ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.vt[i], append([]uintptr{uintptr(unsafe.Pointer(o))}, a...)...)
	return r
}
func (o *comObj) release() { o.call(2) }

type dxgiOutputDesc struct {
	DeviceName               [32]uint16
	Left, Top, Right, Bottom int32
	AttachedToDesktop        int32
	Rotation                 uint32
	Monitor                  uintptr
}

var iidFactory1 = windows.GUID{Data1: 0x770aae78, Data2: 0xf26f, Data3: 0x4dba, Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}

// uscitaDXGI: indice dell'adattatore e dell'uscita con quel nome GDI
func uscitaDXGI(nome string) (int, int, error) {
	var f *comObj
	if r, _, _ := procCreateDXGIFactory1.Call(uintptr(unsafe.Pointer(&iidFactory1)), uintptr(unsafe.Pointer(&f))); r != 0 {
		return 0, 0, fmt.Errorf("DXGI non disponibile (%x)", r)
	}
	defer f.release()
	for a := 0; ; a++ {
		var ad *comObj
		if f.call(12, uintptr(a), uintptr(unsafe.Pointer(&ad))) != 0 { // EnumAdapters1
			break
		}
		for o := 0; ; o++ {
			var out *comObj
			if ad.call(7, uintptr(o), uintptr(unsafe.Pointer(&out))) != 0 { // EnumOutputs
				break
			}
			var d dxgiOutputDesc
			out.call(7, uintptr(unsafe.Pointer(&d))) // GetDesc
			out.release()
			if strings.EqualFold(windows.UTF16ToString(d.DeviceName[:]), nome) {
				ad.release()
				return a, o, nil
			}
		}
		ad.release()
	}
	return 0, 0, fmt.Errorf("uscita DXGI di %s non trovata", nome)
}

// preparaSchermo: acceso, sotto il principale; ritorna le misure del principale e adattatore/uscita DXGI
func preparaSchermo() (principW, principH, adattatore, uscita int, err error) {
	if err = accendiMonitorVirtuale(true); err != nil {
		return
	}
	var nome string
	for i := 0; i < 40 && nome == ""; i++ {
		if nome = schermoVirtuale(); nome == "" {
			time.Sleep(250 * time.Millisecond)
		}
	}
	if nome == "" {
		err = fmt.Errorf("il monitor virtuale non compare fra gli schermi")
		return
	}
	principW, principH = dimensioniPrincipale()
	if err = mettiSotto(nome, 0, principH); err != nil {
		return
	}
	time.Sleep(time.Second)
	adattatore, uscita, err = uscitaDXGI(nome)
	log.Printf("schermo: monitor virtuale %s sotto il principale (%dx%d), DXGI adattatore %d uscita %d",
		nome, principW, principH, adattatore, uscita)
	return
}

func chiudiSchermo() {
	if err := accendiMonitorVirtuale(false); err != nil {
		log.Printf("schermo: %v", err)
	}
}

func nascondiFinestra(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
