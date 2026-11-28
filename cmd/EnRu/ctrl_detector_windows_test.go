package main

import (
	"testing"
	"time"
)

func TestCtrlDetector(t *testing.T) {
	type event struct {
		message uintptr
		key     uint32
		want    int
	}
	leftDown, leftUp := event{wmKeyDown, vkLeftCtrl, -1}, event{wmKeyUp, vkLeftCtrl, 0}
	rightDown, rightUp := event{wmKeyDown, vkRightCtrl, -1}, event{wmKeyUp, vkRightCtrl, 1}
	ignoreLeft, ignoreRight := event{wmKeyUp, vkLeftCtrl, -1}, event{wmKeyUp, vkRightCtrl, -1}
	for _, tt := range []struct {
		name   string
		events []event
	}{
		{"both sides", []event{leftDown, leftUp, rightDown, rightUp}},
		{"auto repeat", []event{leftDown, leftDown, leftUp}},
		{"Ctrl+C", []event{leftDown, {wmKeyDown, 'C', -1}, {wmKeyUp, 'C', -1}, ignoreLeft}},
		{"repeat after cancellation", []event{leftDown, {wmKeyDown, 'C', -1}, leftDown, ignoreLeft}},
		{"two Ctrl keys", []event{leftDown, rightDown, ignoreRight, ignoreLeft}},
		{"system Ctrl", []event{{wmSysKeyDown, vkLeftCtrl, -1}, {wmSysKeyUp, vkLeftCtrl, -1}, leftDown, leftUp}},
		{"system release cancels tap", []event{leftDown, {wmSysKeyUp, vkLeftCtrl, -1}, ignoreLeft}},
		{"debounce", []event{leftDown, leftUp, leftDown, ignoreLeft}},
		{"missing keydown", []event{ignoreLeft, ignoreRight}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var d ctrlDetector
			for i, ev := range tt.events {
				got, _ := d.event(ev.message, ev.key, time.Unix(1, 0).Add(time.Duration(i)*time.Millisecond))
				if got != ev.want {
					t.Fatalf("event %d: got %d, want %d", i, got, ev.want)
				}
			}
		})
	}
}

func TestMouseClickCancelsCtrlTap(t *testing.T) {
	for _, key := range []uint32{vkLeftCtrl, vkRightCtrl} {
		var d ctrlDetector
		now := time.Unix(1, 0)
		if d.mouseEvent(0x0201) {
			t.Fatal("mouse click without Ctrl canceled a tap")
		}
		d.event(wmKeyDown, key, now)
		if !d.mouseEvent(0x0201) {
			t.Fatal("mouse click did not cancel held Ctrl")
		}
		d.event(wmKeyDown, key, now) // Autorepeat must not re-arm the tap.
		if got, _ := d.event(wmKeyUp, key, now); got != -1 {
			t.Fatalf("Ctrl 0x%X with mouse click switched", key)
		}
		d.event(wmKeyDown, key, now)
		d.mouseEvent(0x0200)
		d.mouseEvent(0x020A)
		if got, _ := d.event(wmKeyUp, key, now); got != int(key-vkLeftCtrl) {
			t.Fatalf("Ctrl 0x%X plain tap was not restored", key)
		}
	}
}
