# MiniBin WinRust

A minimalist, standalone Windows 11 x64 Recycle Bin tray utility. Open the Recycle Bin, see its item count and total size, refresh the tray icon, or empty it only after an explicit default-No confirmation. No telemetry, network, services or third-party runtime.

- One instance per interactive Windows session.
- Native Windows stock empty/full bin icons, a stable notification GUID and a hidden top-level window for Explorer's TaskbarCreated broadcast.
- On actual shell-registration failure, retry; a 15-second shell refresh also helps a tray replacement re-observe the icon. This is standard Windows tray behavior, not a WinRust plug-in or a promise of WinRust integration.
- A background shell query every 15 seconds; only actual status changes update the displayed state. Query failure displays unavailable, never pretends the bin is empty.
- Right-click menu: count/size, Open, Empty, Refresh, Exit. Click or keyboard-select opens the bin. Refresh re-registers the icon and queries status.
- Empty confirmation covers every drive and is irreversible. The ordinary automated tests use only fake operations; never test by emptying a real user's bin.

## Build and test

Go 1.26.12 (patched compatible 1.26.x toolchain), Windows x64, CGO disabled. No dependency downloads needed.

    go test ./...
    go vet ./...
    go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o MiniBin.exe .

The portable ZIP includes the executable and the application and Go license notices. Extract the whole ZIP before launching.

The optional NSIS setup is built with explicit candidate input/output paths. It is per-user, installs to LocalAppData/Programs/MiniBin-WinRust, optional sign-in startup registration (fresh install defaults off; silent reinstall preserves the chosen preference; explicit /AUTORUN enables or /NOAUTORUN disables), and removes only its known files and exact owned registration on uninstall. The finish page offers an optional launch; no shortcut is created or replaced. Exit the tray before install/upgrade/uninstall. A directory with additional files is not recursively removed.

See [QUALIFICATION.md](QUALIFICATION.md) for the measured test results and limitations. See [ATTRIBUTION.md](ATTRIBUTION.md) and [LICENSE](LICENSE). This is an independent fork, not original MiniBin/MicroBin or a WinRust component.
