# Qualification — 0.1.0-beta.1

This candidate is a prerelease for Windows 11 x64. It is an independent Windows tray utility, not a WinRust plug-in. The original 0.1.0-dev qualification is preserved in commit `23125f08b152e6886abb4b2dee63c9460fb84465`; the beta was rebuilt and independently retested.

## Checks that passed

- Go 1.26.12, Windows amd64, CGO disabled, standard library only. Six tests passed: status formatting, confirmation/refusal with fake operations, tray registration and retry, Windows ABI layout, and an actual isolated named mutex. `go vet` and formatting passed. The beta console build returned `MiniBin 0.1.0-beta.1`.
- The installer and portable ZIP each contained the exact five application payload files, including the executable, CC0 application license, attribution, and exact Go SDK LICENSE and PATENTS notices. Their extracted hashes matched independently. The executable is identical in both packages.
- In an ordinary, non-administrator Windows 11 virtual machine, the beta installer completed a fresh install with startup off, explicit enable, default silent reinstall preserving startup, explicit disable, and re-enable. A synthetic file placed in the installation directory remained unchanged across these operations.
- Both the installed executable's SHA-256 and installation registration matched the candidate, including the beta DisplayVersion and all four installed notice file hashes at each install. A second launch exited while the first remained active.
- The actual Explorer process restarted. The original MiniBin process survived and recovered its registered tray position. The tray status and keyboard context menu were visible.
- The test started with an empty guest Recycle Bin. A single synthetic 4,096-byte file was recycled. The tooltip and menu displayed `1 item · 4.0 KiB`. Choosing Empty showed an irreversible all-drives confirmation with No focused by default. Choosing No left the observed item count and size unchanged. No Recycle Bin was emptied.
- Over a 60.1-second guest idle sample, measured process CPU time increased by 0 seconds at the available resolution; maximum sampled working set was 17,113,088 bytes, private memory 15,265,792 bytes, with seven threads and 254 handles. These are sample observations, not guarantees across hardware.
- Graceful tray exit followed by silent uninstall removed the known application directory (including both Go notices), uninstall registration and startup registration. The original guest snapshot was restored.

## Remaining acceptance checks

- The utility uses standard Windows tray APIs. No WinRust-specific integration or compatibility claim is made.
- Startup registration and preference preservation passed; a new sign-in was not attempted because the isolated test account was already signed in and no safe reauthentication route was available. Actual sign-in startup remains unverified.
- Actual irreversible emptying was deliberately not performed. Fake-operation confirmation tests and actual cancel-before-action behavior passed.
- The interactive installer checkbox and finish launch were not used in the silent lifecycle qualification. The portable ZIP is statically verified; the identical executable was launched from its native installed location.

## Exact candidate

| File | Bytes | SHA-256 |
|---|---:|---|
| `MiniBin.exe` (contained in both packages) | 1,749,504 | `7FBA132D52E2A4A97225405F3A6126854F4DD9B5710397D3D87320964EDEB6E3` |
| `MiniBin-0.1.0-beta.1-win64-Setup.exe` | 719,990 | `73A4E1DDDFF2D1B11945037544DD81BD691F90CB8FD4FA762EAB95AAA1757B1E` |
| `MiniBin-0.1.0-beta.1-win64-Portable.zip` | 740,694 | `F7266FA91B763AC6125AB924FDD7CFD1651A5960381559939ED152E694130BEB` |

The executable is native Windows x64; NSIS uses its standard 32-bit bootstrap but installs only on Windows 11 x64. Packages are unsigned. The unmodified standard NSIS 3.13 bootstrap is created by [NSIS](https://nsis.sourceforge.io/), with its license and LZMA linking exception documented in the official [NSIS licensing information](https://nsis.sourceforge.io/License). The version and SHA-256 pins above identify the reviewed prerelease artifacts.
