package main

import (
	"errors"
	"testing"
)

type fakeTray struct {
	calls                      []string
	addOK, modifyOK, versionOK bool
}

func (f *fakeTray) add(binStatus) bool    { f.calls = append(f.calls, "add"); return f.addOK }
func (f *fakeTray) modify(binStatus) bool { f.calls = append(f.calls, "modify"); return f.modifyOK }
func (f *fakeTray) setVersion() bool      { f.calls = append(f.calls, "version"); return f.versionOK }
func (f *fakeTray) remove()               { f.calls = append(f.calls, "remove") }

func calls(t *testing.T, f *fakeTray, want ...string) {
	t.Helper()
	if len(f.calls) != len(want) {
		t.Fatalf("calls=%v, want %v", f.calls, want)
	}
	for i := range want {
		if f.calls[i] != want[i] {
			t.Fatalf("calls=%v, want %v", f.calls, want)
		}
	}
	f.calls = nil
}

func TestStatusFormatsCountBytesAndUnknown(t *testing.T) {
	for _, c := range []struct {
		n, b int64
		want string
	}{
		{0, 0, "0 items · 0 B"},
		{1, 100, "1 item · 100 B"},
		{2, 1536, "2 items · 1.5 KiB"},
		{99, 1 << 30, "99 items · 1.0 GiB"},
		{-1, 0, "Recycle Bin status unavailable"},
		{1, -1, "Recycle Bin status unavailable"},
	} {
		if got := checkedStatus(c.n, c.b).summary(); got != c.want {
			t.Errorf("%d %d: %q", c.n, c.b, got)
		}
	}
}

func TestEmptyRefusesUnknownZeroAndDeclined(t *testing.T) {
	confirmed, emptied := 0, 0
	confirm := func() bool { confirmed++; return false }
	empty := func() error { emptied++; return errors.New("synthetic failure") }
	for _, s := range []binStatus{{}, checkedStatus(0, 0), checkedStatus(3, 20)} {
		did, err := confirmEmpty(s, confirm, empty)
		if did || err != nil {
			t.Fatal("refused action reached fake empty")
		}
	}
	if confirmed != 1 || emptied != 0 {
		t.Fatalf("confirmation=%d empty=%d", confirmed, emptied)
	}
	did, err := confirmEmpty(checkedStatus(3, 20), func() bool { return true }, empty)
	if !did || err == nil || emptied != 1 {
		t.Fatal("confirmed fake error not surfaced")
	}
}

func TestTrayInitialChangeHeartbeatAndRestart(t *testing.T) {
	f := &fakeTray{addOK: true, modifyOK: true, versionOK: true}
	var s trayState
	empty := checkedStatus(0, 0)
	full := checkedStatus(4, 4096)
	s.update(f, empty, false)
	calls(t, f, "add", "version")
	if !s.registered || !s.version4 {
		t.Fatal("not registered")
	}
	s.update(f, empty, false)
	calls(t, f)
	s.update(f, full, false)
	calls(t, f, "modify")
	s.update(f, full, true)
	calls(t, f, "modify")
	s.shellRestart(f)
	calls(t, f, "add", "version")
	if s.status != full {
		t.Fatal("lost last status")
	}
	s.close(f)
	calls(t, f, "remove")
	s.close(f)
	calls(t, f)
}

func TestTrayRetriesShellFailureAndAmbiguousDuplicate(t *testing.T) {
	f := &fakeTray{}
	var s trayState
	empty := checkedStatus(0, 0)
	s.update(f, empty, false)
	calls(t, f, "add", "modify")
	if s.registered {
		t.Fatal("false registered")
	}
	f.modifyOK = true
	s.update(f, empty, true)
	calls(t, f, "add", "modify", "version")
	if !s.registered || s.version4 {
		t.Fatal("old callback fallback missing")
	}
	f.modifyOK = false
	f.addOK = true
	f.versionOK = true
	s.update(f, checkedStatus(1, 100), true)
	calls(t, f, "modify", "add", "version")
	if !s.registered || !s.version4 {
		t.Fatal("recovery failed")
	}
	s.close(f)
	calls(t, f, "remove")
}
