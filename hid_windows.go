package main

import (
	"encoding/binary"
	"golang.org/x/sys/windows"
	"unsafe"
)

// Windows Precision Touchpad top-level collection. Parse the driver's report
// descriptor with hid.dll instead of assuming a device-specific byte layout.
var hid = windows.NewLazySystemDLL("hid.dll")
var getCaps = hid.NewProc("HidP_GetCaps")
var getValueCaps = hid.NewProc("HidP_GetValueCaps")
var getUsages = hid.NewProc("HidP_GetUsages")
var getValue = hid.NewProc("HidP_GetUsageValue")

const hidOK = 0x110000
const digitizer = 13
const desktop = 1

type rawDevice struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}

func raw(on bool) bool {
	d := rawDevice{digitizer, 5, 0x100, hwnd} // RIDEV_INPUTSINK
	if !on {
		d.Flags = 1
		d.Target = 0
	} // RIDEV_REMOVE
	ok, _, _ := user.NewProc("RegisterRawInputDevices").Call(uintptr(unsafe.Pointer(&d)), 1, unsafe.Sizeof(d))
	return ok != 0
}

type valueCap struct {
	Page                                                          uint16
	ReportID, Alias                                               byte
	BitField, Link, LinkUsage, LinkPage                           uint16
	Range, StringRange, DesignatorRange, Absolute, Null, Reserved byte
	Bits, Count                                                   uint16
	Reserved2                                                     [5]uint16
	Exp, Units                                                    uint32
	Low, High, PhysicalLow, PhysicalHigh                          int32
	Usage, Last                                                   uint16
	Tail                                                          [6]uint16
}
type axes struct {
	link uint16
	id   byte
	x, y valueCap
}
type touchDevice struct {
	desc    []byte
	fingers []axes
}

func describe(device uintptr) *touchDevice {
	info := user.NewProc("GetRawInputDeviceInfoW")
	var n uint32
	const preparsed = 0x20000005
	info.Call(device, preparsed, 0, uintptr(unsafe.Pointer(&n)))
	if n == 0 || n > 1<<20 {
		return nil
	}
	d := &touchDevice{desc: make([]byte, n)}
	r, _, _ := info.Call(device, preparsed, uintptr(unsafe.Pointer(&d.desc[0])), uintptr(unsafe.Pointer(&n)))
	if uint32(r) == 0xffffffff {
		return nil
	}
	var caps [32]uint16
	r, _, _ = getCaps.Call(uintptr(unsafe.Pointer(&d.desc[0])), uintptr(unsafe.Pointer(&caps[0])))
	if r != hidOK || caps[0] != 5 || caps[1] != digitizer {
		return nil
	}
	count := caps[24]
	if count == 0 || count > 4096 {
		return nil
	}
	values := make([]valueCap, count)
	r, _, _ = getValueCaps.Call(0, uintptr(unsafe.Pointer(&values[0])), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&d.desc[0])))
	if r != hidOK {
		return nil
	}
	for _, v := range values[:count] {
		if v.Page != desktop || v.Link == 0 || v.High <= v.Low {
			continue
		}
		i := 0
		for i < len(d.fingers) && (d.fingers[i].link != v.Link || d.fingers[i].id != v.ReportID) {
			i++
		}
		if i == len(d.fingers) {
			d.fingers = append(d.fingers, axes{link: v.Link, id: v.ReportID})
		}
		has := func(u uint16) bool { return v.Usage == u || v.Range != 0 && v.Usage <= u && u <= v.Last }
		if has(48) {
			d.fingers[i].x = v
		}
		if has(49) {
			d.fingers[i].y = v
		}
	}
	return d
}
func (d *touchDevice) value(report []byte, page, link, usage uint16) (uint32, bool) {
	var value uint32
	r, _, _ := getValue.Call(0, uintptr(page), uintptr(link), uintptr(usage), uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&d.desc[0])), uintptr(unsafe.Pointer(&report[0])), uintptr(len(report)))
	return value, r == hidOK
}
func (d *touchDevice) read(report []byte) {
	contacts, hasCount := d.value(report, digitizer, 0, 0x54)
	if hasCount && contacts > 1 {
		blockTouch()
		return
	}
	count := 0
	matched := false
	var pos Point
	for _, a := range d.fingers {
		if a.id != report[0] || a.x.High <= a.x.Low || a.y.High <= a.y.Low {
			continue
		}
		var usages [64]uint16
		n := uint32(len(usages))
		r, _, _ := getUsages.Call(0, digitizer, uintptr(a.link), uintptr(unsafe.Pointer(&usages[0])), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&d.desc[0])), uintptr(unsafe.Pointer(&report[0])), uintptr(len(report)))
		if r != hidOK {
			continue
		}
		matched = true
		tip := false
		for _, u := range usages[:n] {
			if u == 0x42 {
				tip = true
			}
		}
		if !tip {
			continue
		}
		x, xok := d.value(report, desktop, a.link, 48)
		y, yok := d.value(report, desktop, a.link, 49)
		if !xok || !yok {
			blockTouch()
			return
		}
		count++
		pos = Point{(float64(x) - float64(a.x.Low)) / (float64(a.x.High) - float64(a.x.Low)), (float64(y) - float64(a.y.Low)) / (float64(a.y.High) - float64(a.y.Low))}
	}
	if !matched {
		return
	}
	switch count {
	case 0:
		if live.stroke.Zone != "" {
			sample("up", live.last)
		}
	case 1:
		if live.stroke.Zone == "" {
			sample("down", pos)
		} else {
			sample("move", pos)
		}
	default:
		blockTouch()
	}
}
func blockTouch() {
	unlockPointer()
	live.blocked = true
	sample("cancel", live.last)
	toast("Use one finger · release and retry")
}

var rawData = user.NewProc("GetRawInputData")

func readRaw(handle uintptr) {
	if !live.held || live.blocked || cfg.Screen || !pressed() {
		return
	}
	// RAWINPUTHEADER is 24 bytes on both supported 64-bit architectures.
	var buf [8192]byte
	n := uint32(len(buf))
	r, _, _ := rawData.Call(handle, 0x10000003, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 24)
	if r < 33 || r > uintptr(len(buf)) || binary.LittleEndian.Uint32(buf[:]) != 2 {
		return
	}
	device := uintptr(binary.LittleEndian.Uint64(buf[8:]))
	if device != live.handle {
		live.handle = device
		live.pad = describe(device)
	}
	if live.pad == nil {
		return
	}
	size := int(binary.LittleEndian.Uint32(buf[24:]))
	count := int(binary.LittleEndian.Uint32(buf[28:]))
	if size == 0 || count > (int(r)-32)/size {
		return
	}
	for i := 0; i < count && !live.blocked; i++ {
		live.pad.read(buf[32+i*size : 32+(i+1)*size])
	}
}
