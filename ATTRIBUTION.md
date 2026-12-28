# Attribution

This project is an independent WinRust-oriented fork of [ktamkyaz/minibin](https://github.com/ktamkyaz/minibin), upstream commit 96613ae002c17f9fb76acc7b5d15c231067ae47a. The upstream project is CC0-1.0; its original license and Git history are preserved. This fork is not affiliated with WinRust or the original e-sushi MiniBin/MicroBin.

The replacement tray implementation uses only the Go standard library and Windows APIs. Runtime Recycle Bin images are provided by Windows via SHGetStockIconInfo, not extracted or redistributed. The original repository contained ICO assets and a preview image; this fork removes them from the active tree and preserves their upstream Git history. The executable and installer do not embed them. No legacy MiniBin/MicroBin source, icons, or other assets are used.
