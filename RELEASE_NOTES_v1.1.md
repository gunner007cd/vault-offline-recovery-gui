# Vault Offline Recovery GUI v1.1

The Windows recovery companion now includes the complete ten-state Restore-chan mascot lineup, a distinct verified partial-restore warning, and a fix for overlapping text when scrolling the recovery summary.

## What's new

- Replaced the embedded mascots with ten coordinated 192×192 transparent PNGs: Idle, Thinking/Scanning, Locked, Preparing, Long Wait, Restoring/Extracting, Success, Warning, Failure, and Cancelled.
- Added **Warning-chan** for restores that the original Vault CLI verifies as completed but reports one or more skipped paths. A warning is not silently treated as a clean success.
- The recovery summary now identifies **VERIFIED PARTIAL RESTORE**, displays counts, and lists skipped paths and reasons from Vault's original JSON report.
- Preserved success for verified reports with no skipped paths. Renamed paths and pruned entries alone do not trigger the warning.
- Fixed a Win32 text-control repaint problem that could leave overlapping/ghosted lines when scrolling the read-only recovery summary.
- Added regression tests and a non-release Windows CI workflow.

## Safety and compatibility

The GUI still uses the **unmodified official Vault recovery executable** and never performs extraction or decryption itself. Backup discovery and inspection remain read-only. Restores still require selecting data, entering `RESTORE`, confirming the preflight review, and choosing a destination. The GUI does not request `--overwrite`.

The original `vault-windows-amd64.exe` executable and any keys or passphrase files are **not included**. Obtain and verify the official Vault CLI separately.

## Validation

Automated Go tests, Windows vet, Windows test compilation, and the Windows x64 GUI build passed in GitHub Actions. Windows testing also confirmed that a classic test backup with a symbolic link produces a verified partial-restore warning with the skipped-link reason shown, and that the summary scrolling repaint fix looks correct.

This release contains an unsigned Windows x64 executable and a matching `.sha256` file; verify the checksum before use. The v1.0 release remains available.
