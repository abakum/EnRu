package main

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/abakum/EnRu/internal/winhotkey"
)

func TestLegacyTaskbarActivatesNextWindowBeforePosting(t *testing.T) {
	var got []string
	class, matched, skipped := switchLegacyWindows(1, "Shell_TrayWnd", 7,
		func(hwnd uintptr) string { return [...]string{"", "Shell_TrayWnd", "Notepad"}[hwnd] },
		func(hwnd uintptr) uintptr { return hwnd + 1 },
		func(hwnd, hkl uintptr) { got = append(got, fmt.Sprintf("post %d layout %d", hwnd, hkl)) },
		func(hwnd uintptr) uintptr { return [...]uintptr{0, 8, 7}[hwnd] },
		func(hwnd uintptr) { got = append(got, fmt.Sprintf("activate %d", hwnd)) },
	)
	if !matched || skipped || class != "Notepad" || !slices.Equal(got, []string{"post 1 layout 7", "activate 2", "post 2 layout 7"}) {
		t.Fatalf("class=%q matched=%t skipped=%t calls=%v", class, matched, skipped, got)
	}
}

func TestDispatchSwitch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		local bool
		err   error
		want  []string
	}{
		{"local", true, nil, []string{"emulate", "beep"}},
		{"global", false, nil, []string{"beep", "legacy"}},
		{"SPI failure after local", true, errors.New("SPI failed"), []string{"beep", "legacy"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			dispatchSwitch(switchRequest{index: 1, foreground: winhotkey.Foreground{Window: 42}}, tc.local, tc.err, func(index int, foreground winhotkey.Foreground) {
				if index != 1 || foreground.Window != 42 {
					t.Fatalf("unexpected tap: %d, %+v", index, foreground)
				}
				got = append(got, "emulate")
			}, func(index int) {
				if index != 1 {
					t.Fatalf("unexpected tap: %d", index)
				}
				got = append(got, "legacy")
			}, func(freq uint) {
				if freq != FreqRu {
					t.Fatalf("unexpected frequency: %d", freq)
				}
				got = append(got, "beep")
			})
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
