//go:build linux

package xbox

import (
	"testing"
	"unsafe"
)

func TestUInputKernelABI(t *testing.T) {
	if got := unsafe.Sizeof(uinputSetup{}); got != 92 {
		t.Fatalf("sizeof(uinputSetup) = %d, want 92", got)
	}
	if got := unsafe.Sizeof(uinputAbsSetup{}); got != 28 {
		t.Fatalf("sizeof(uinputAbsSetup) = %d, want 28", got)
	}
	if uiDevCreate != 0x5501 {
		t.Fatalf("uiDevCreate = 0x%x, want 0x5501", uiDevCreate)
	}
	if uiDevDestroy != 0x5502 {
		t.Fatalf("uiDevDestroy = 0x%x, want 0x5502", uiDevDestroy)
	}
	if uiDevSetup != 0x405c5503 {
		t.Fatalf("uiDevSetup = 0x%x, want 0x405c5503", uiDevSetup)
	}
	if uiAbsSetup != 0x401c5504 {
		t.Fatalf("uiAbsSetup = 0x%x, want 0x401c5504", uiAbsSetup)
	}
	if uiSetEvBit != 0x40045564 {
		t.Fatalf("uiSetEvBit = 0x%x, want 0x40045564", uiSetEvBit)
	}
	if uiSetKeyBit != 0x40045565 {
		t.Fatalf("uiSetKeyBit = 0x%x, want 0x40045565", uiSetKeyBit)
	}
	if uiSetAbsBit != 0x40045567 {
		t.Fatalf("uiSetAbsBit = 0x%x, want 0x40045567", uiSetAbsBit)
	}
	if vendorMicrosoft != 0x045e || productXboxOnePad != 0x02ea {
		t.Fatalf("unexpected Xbox One USB ID: %04x:%04x", vendorMicrosoft, productXboxOnePad)
	}
}
