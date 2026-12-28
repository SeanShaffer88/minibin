// MiniBin WinRust edition: native tray companion.
package main

import (
	"fmt"
)

const appName = "MiniBin"
const version = "0.1.0-beta.1"

type binStatus struct {
	count int64
	size  int64
	known bool
}

func checkedStatus(count, size int64) binStatus {
	if count < 0 || size < 0 {
		return binStatus{}
	}
	return binStatus{count: count, size: size, known: true}
}

func displaySize(bytes int64) string {
	if bytes < 0 {
		return "Unknown size"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func (s binStatus) summary() string {
	if !s.known {
		return "Recycle Bin status unavailable"
	}
	noun := "items"
	if s.count == 1 {
		noun = "item"
	}
	return fmt.Sprintf("%d %s · %s", s.count, noun, displaySize(s.size))
}

func (s binStatus) canEmpty() bool { return s.known && s.count > 0 }

// This policy has no shell API or destructive behavior until the caller
// supplies the real, explicitly confirmed UI adapter.
func confirmEmpty(s binStatus, confirm func() bool, empty func() error) (bool, error) {
	if !s.canEmpty() || !confirm() {
		return false, nil
	}
	return true, empty()
}

// Tray protocol is centralized so add, modify, Explorer restart and retry
// behavior can be exercised without opening the actual desktop tray.
type trayOps interface {
	add(binStatus) bool
	modify(binStatus) bool
	setVersion() bool
	remove()
}

type trayState struct {
	registered bool
	version4   bool
	status     binStatus
}

func (t *trayState) update(ops trayOps, s binStatus, force bool) {
	if t.registered && !force && t.status == s {
		return
	}
	t.status = s
	if t.registered && ops.modify(s) {
		return
	}
	t.registered = false
	t.version4 = false
	// The shell can already have our GUID after an ambiguous failure.
	// Try Add, then one Modify; never delete another app's icon.
	if ops.add(s) || ops.modify(s) {
		t.registered = true
		t.version4 = ops.setVersion()
	}
}

func (t *trayState) shellRestart(ops trayOps) {
	t.registered = false
	t.version4 = false
	t.update(ops, t.status, true)
}

func (t *trayState) close(ops trayOps) {
	if t.registered {
		ops.remove()
	}
	t.registered, t.version4 = false, false
}
