//go:build darwin

package macos

import (
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Apple Events constants from CoreServices/AE/AppleEvents.h.
const (
	aeTypeBundleID   uint32 = 0x62756e64 // 'bund'
	aeTypeWildCard   uint32 = 0x2a2a2a2a // '****'
	aeNoErr          int32  = 0
	aeProcNotFound   int32  = -600
	aeEventNotPermit int32  = -1743 // errAEEventNotPermitted
	aeEventWouldAsk  int32  = -1744 // errAEEventWouldRequireUserConsent
)

// aeDesc matches C's `struct AEDesc { DescType descriptorType; AEDataStorage dataHandle; }`
// on 64-bit macOS (4-byte DescType + 4-byte padding + 8-byte handle pointer).
type aeDesc struct {
	descriptorType uint32
	_              uint32
	dataHandle     uintptr
}

var (
	aeOnce      sync.Once
	aeLoaded    bool
	aeCreate    func(typeCode uint32, dataPtr uintptr, dataSize int64, result *aeDesc) int16
	aeDetermine func(target *aeDesc, eventClass uint32, eventID uint32, askUser uint8) int32
	aeDispose   func(desc *aeDesc) int16
)

func loadAE() bool {
	aeOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreServices.framework/Frameworks/AE.framework/AE", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			lib, err = purego.Dlopen("/System/Library/Frameworks/CoreServices.framework/CoreServices", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err != nil {
				return
			}
		}
		purego.RegisterLibFunc(&aeCreate, lib, "AECreateDesc")
		purego.RegisterLibFunc(&aeDetermine, lib, "AEDeterminePermissionToAutomateTarget")
		purego.RegisterLibFunc(&aeDispose, lib, "AEDisposeDesc")
		aeLoaded = true
	})
	return aeLoaded
}

func determineAutomationStatus(targetBundle string) (int32, bool) {
	if targetBundle == "" || !loadAE() {
		return 0, false
	}
	b := []byte(targetBundle)
	var desc aeDesc
	if err := aeCreate(aeTypeBundleID, uintptr(unsafe.Pointer(&b[0])), int64(len(b)), &desc); err != 0 {
		return 0, false
	}
	defer aeDispose(&desc)
	// askUserIfNeeded = 0 (false): strictly read-only, never shows a macOS prompt.
	st := aeDetermine(&desc, aeTypeWildCard, aeTypeWildCard, 0)
	return st, true
}

// defaultProbeAutomation asks macOS's AE framework directly whether the
// current process is authorized to send Apple Events to targetBundle, without
// showing any dialog. Works even when user TCC.db is unreadable or absent
// (e.g. macOS 26/27 or before Full Disk Access is granted).
func defaultProbeAutomation(targetBundle string) (state string, asked bool, ok bool) {
	st, loaded := determineAutomationStatus(targetBundle)
	if !loaded {
		return "", false, false
	}
	if st == aeProcNotFound && targetBundle == systemEvents {
		// System Events is a faceless background agent; if it is not running
		// yet, launch it invisibly in the background (no Dock icon, no prompt)
		// and re-query so the check stays authoritative.
		if _, err := Output("open", "-g", "-j", "-b", systemEvents); err == nil {
			for range 6 {
				time.Sleep(150 * time.Millisecond)
				if st2, ok2 := determineAutomationStatus(targetBundle); ok2 && st2 != aeProcNotFound {
					st = st2
					break
				}
			}
		}
	}
	switch st {
	case aeNoErr:
		return AccessGranted, true, true
	case aeEventNotPermit:
		return AccessMissing, true, true
	case aeEventWouldAsk:
		return AccessMissing, false, true
	default:
		return "", false, false
	}
}
