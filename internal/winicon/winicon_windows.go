// Package winicon gives the terminal window hosting discordo its own icon and
// taskbar identity. Without it Windows Terminal shows its own icon, because the
// taskbar groups windows by the AppUserModelID of the process that owns them.
package winicon

import (
	"log/slog"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// AppID must match the System.AppUserModel.ID of the installed shortcuts, so
// that the running window groups with the pinned one.
const AppID = "DiscordoVoice.Discordo"

const (
	iconResourceID = 1
	imageIcon      = 1
	wmSetIcon      = 0x0080
	iconSmall      = 0
	iconBig        = 1
	gaRootOwner    = 3
	smCXIcon       = 11
	smCXSmallIcon  = 49
	smtoAbortHung  = 0x0002
	vtLPWSTR       = 31

	pidRelaunchCommand = 2
	pidRelaunchIcon    = 3
	pidRelaunchName    = 4
	pidAppID           = 5
)

type guid struct {
	d1     uint32
	d2, d3 uint16
	d4     [8]byte
}

type propertyKey struct {
	fmtid guid
	pid   uint32
}

type propVariant struct {
	vt  uint16
	_   [3]uint16
	val unsafe.Pointer
	_   uintptr
}

// propertyStore mirrors the COM IPropertyStore layout.
type propertyStore struct{ vtbl *propertyStoreVtbl }

type propertyStoreVtbl struct {
	queryInterface, addRef, release     uintptr
	getCount, getAt, getValue, setValue uintptr
	commit                              uintptr
}

var (
	iidPropertyStore = guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	fmtidAppUserMode = guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}

	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	getConsoleWindow   = kernel32.NewProc("GetConsoleWindow")
	getModuleHandle    = kernel32.NewProc("GetModuleHandleW")
	getAncestor        = user32.NewProc("GetAncestor")
	getSystemMetrics   = user32.NewProc("GetSystemMetrics")
	loadImage          = user32.NewProc("LoadImageW")
	sendMessageTimeout = user32.NewProc("SendMessageTimeoutW")
	getPropertyStore   = shell32.NewProc("SHGetPropertyStoreForWindow")
	coInitializeEx     = ole32.NewProc("CoInitializeEx")
	coUninitialize     = ole32.NewProc("CoUninitialize")
)

// Apply sets the icon and taskbar identity of the hosting window and returns a
// function that undoes it. Failures are only logged: this is cosmetic.
func Apply() (restore func()) {
	hwnd := hostWindow()
	if hwnd == 0 {
		return func() {}
	}

	module, _, _ := getModuleHandle.Call(0)
	big, small := loadIcon(module, smCXIcon), loadIcon(module, smCXSmallIcon)
	if big == 0 || small == 0 {
		// Built without the .syso resource.
		return func() {}
	}

	props := map[uint32]string{pidAppID: AppID, pidRelaunchName: "Discordo Voice"}
	if exe, err := os.Executable(); err == nil {
		props[pidRelaunchCommand] = `"` + exe + `"`
		props[pidRelaunchIcon] = exe + ",0"
	}

	oldBig, oldSmall := setIcon(hwnd, iconBig, big), setIcon(hwnd, iconSmall, small)
	setIdentity(hwnd, props)

	return func() {
		// The window outlives us when discordo was started from a shell.
		setIdentity(hwnd, map[uint32]string{pidRelaunchCommand: "", pidRelaunchIcon: "", pidRelaunchName: "", pidAppID: ""})
		setIcon(hwnd, iconBig, oldBig)
		setIcon(hwnd, iconSmall, oldSmall)
	}
}

// hostWindow returns the visible terminal window. Under Windows Terminal the
// console window is a hidden pseudo window owned by the real one.
func hostWindow() uintptr {
	console, _, _ := getConsoleWindow.Call()
	if console == 0 {
		return 0
	}
	root, _, _ := getAncestor.Call(console, gaRootOwner)
	return root
}

func loadIcon(module uintptr, metric uintptr) uintptr {
	size, _, _ := getSystemMetrics.Call(metric)
	icon, _, _ := loadImage.Call(module, iconResourceID, imageIcon, size, size, 0)
	return icon
}

func setIcon(hwnd, kind, icon uintptr) (previous uintptr) {
	sendMessageTimeout.Call(hwnd, wmSetIcon, kind, icon, smtoAbortHung, 1000, uintptr(unsafe.Pointer(&previous)))
	return previous
}

// setIdentity writes the System.AppUserModel properties; "" clears one.
func setIdentity(hwnd uintptr, props map[uint32]string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := coInitializeEx.Call(0, 2); int32(hr) >= 0 {
		defer coUninitialize.Call()
	}

	var store *propertyStore
	hr, _, _ := getPropertyStore.Call(hwnd, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store)))
	if int32(hr) < 0 || store == nil {
		slog.Debug("failed to get window property store", "hresult", uint32(hr))
		return
	}
	defer syscall.SyscallN(store.vtbl.release, uintptr(unsafe.Pointer(store)))

	// The ID goes last: the taskbar reads the relaunch properties when it changes.
	for _, pid := range []uint32{pidRelaunchCommand, pidRelaunchIcon, pidRelaunchName, pidAppID} {
		value, ok := props[pid]
		if !ok {
			continue
		}
		key := propertyKey{fmtidAppUserMode, pid}
		var variant propVariant
		if value != "" {
			text, err := syscall.UTF16PtrFromString(value)
			if err != nil {
				continue
			}
			variant = propVariant{vt: vtLPWSTR, val: unsafe.Pointer(text)}
		}
		hr, _, _ := syscall.SyscallN(store.vtbl.setValue, uintptr(unsafe.Pointer(store)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&variant)))
		if int32(hr) < 0 {
			slog.Debug("failed to set window property", "pid", pid, "hresult", uint32(hr))
		}
	}
}
