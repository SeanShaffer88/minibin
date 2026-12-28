# Qualification — 0.1.0-dev

This candidate is a prerelease for Windows 11 x64. It is an independent tray companion, not a WinRust plug-in. Native WinRust compatibility has not yet been demonstrated.

## Checks that passed

- Go 1.26.12, Windows amd64, CGO disabled, standard library only. Six tests passed: status formatting, confirmation/refusal with fake operations, tray registration and retry, Windows ABI layout, and an actual isolated named mutex. `go vet` passed.
- The GUI executable returned its version from the command line without starting the tray or querying the Recycle Bin. The installer payload, including the executable and both license/attribution files, matched the candidate and source hashes.
- In an ordinary, non-administrator Windows 11 virtual machine, the installer completed a fresh install with startup off, explicit enable, default silent reinstall preserving startup, explicit disable, and re-enable. A synthetic file placed in the installation directory remained unchanged across these operations.
- Both the installed executable's SHA-256 and installation registration matched the expected candidate. A second launch exited while the first remained active.
- The actual Explorer process restarted. The original MiniBin process survived and recovered its registered tray position. The tray status and keyboard context menu were visible.
- The test started with an empty guest Recycle Bin. A single synthetic 4,096-byte file was recycled. The tooltip and menu displayed `1 item · 4.0 KiB`. Choosing Empty showed an irreversible all-drives confirmation with No focused by default. Choosing No left the observed item count and size unchanged. No Recycle Bin was emptied.
- Over a 60.08-second guest idle sample, measured process CPU time increased by 0 seconds at the available resolution; maximum sampled working set was 17,080,320 bytes, private memory 15,273,984 bytes, with seven threads and 254 handles. These are sample observations, not guarantees across hardware.
- Graceful tray exit followed by silent uninstall removed the known application directory, uninstall registration and startup registration. The original guest snapshot was restored.

## Remaining acceptance checks

- WinRust was not installed in the guest, so actual WinRust tray recovery after a WinRust-only restart is unverified. Explorer recovery passed independently.
- Startup registration and preference preservation passed; a new sign-in was not attempted because the isolated test account was already signed in and no safe reauthentication route was available. Actual sign-in startup remains unverified.
- Actual irreversible emptying was deliberately not performed. Fake-operation confirmation tests and actual cancel-before-action behavior passed.
- The interactive installer checkbox and finish launch were not used in the silent lifecycle qualification.

## Exact candidate

| File | Bytes | SHA-256 |
|---|---:|---|
| `MiniBin.exe` | 1,749,504 | `E9DE4FCDD4BFC18BE02BD8FA8E6EFD8DAA4791BA89F279B7E22C77AB524F1F4C` |
| `MiniBin-0.1.0-dev-win64-Setup.exe` | 717,859 | `A5E00D0FFE5D38C332859522AD69B3DC38A1CE8E466323AA476414FB11622071` |

The executable is native Windows x64; NSIS uses its standard 32-bit bootstrap but installs only on Windows 11 x64. Neither candidate is Authenticode-signed. The version and SHA-256 pins above identify the reviewed prerelease artifacts.
