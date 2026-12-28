package main

import (
	"golang.org/x/sys/windows"
	"testing"
	"unsafe"
)

func TestWindowsABI(t *testing.T) {
	var a valueCap
	if unsafe.Sizeof(a) != 72 || unsafe.Offsetof(a.Low) != 40 || unsafe.Offsetof(a.Usage) != 56 {
		t.Fatal("HIDP_VALUE_CAPS layout")
	}
	if unsafe.Sizeof(input{}) != 40 || unsafe.Sizeof(rawDevice{}) != 16 {
		t.Fatal("64-bit Windows INPUT / RAWINPUTDEVICE layout")
	}
	for _, p := range []*windows.LazyProc{getCaps, getValueCaps, getValue, getUsages, sendInput, rawData, subclass, next} {
		if err := p.Find(); err != nil {
			t.Fatal(err)
		}
	}
}
