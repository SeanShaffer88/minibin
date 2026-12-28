//go:build windows && amd64

package main

import (
	"crypto/rand"
	"encoding/hex"
	"testing"
	"unsafe"
)

// SDK structure layout checks; no calls to Win32 tray or disk APIs.
func TestWindows64StructureLayout(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want uintptr
	}{
		{"SHQUERYRBINFO", unsafe.Sizeof(queryBinInfo{}), 24},
		{"NOTIFYICONDATAW", unsafe.Sizeof(notifyIconData{}), 976},
		{"WNDCLASSEXW", unsafe.Sizeof(windowClassEx{}), 80},
		{"MSG", unsafe.Sizeof(message{}), 48},
		{"SHSTOCKICONINFO", unsafe.Sizeof(stockIconInfo{}), 544},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %d want %d", c.name, c.got, c.want)
		}
	}
}

func TestActualNamedMutexRejectsSecondSyntheticInstance(t *testing.T) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	name := "Local\\MiniBin.Synthetic." + hex.EncodeToString(random)
	first, owned, err := acquireMutex(name)
	if err != nil || !owned || first == 0 {
		t.Fatal("first synthetic mutex not acquired")
	}
	defer func() {
		if first != 0 {
			kernel32.NewProc("CloseHandle").Call(first)
		}
	}()
	if second, owned, err := acquireMutex(name); err != nil || owned || second != 0 {
		if second != 0 {
			kernel32.NewProc("CloseHandle").Call(second)
		}
		t.Fatal("second synthetic instance was not refused")
	}
	kernel32.NewProc("CloseHandle").Call(first)
	first = 0
	third, owned, err := acquireMutex(name)
	if err != nil || !owned || third == 0 {
		t.Fatal("released synthetic name not reacquired")
	}
	kernel32.NewProc("CloseHandle").Call(third)
}
