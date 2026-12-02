# Vault Offline Recovery GUI v1.1

Version 1.1 improves recovery status reporting, refreshes the application's visual feedback, and fixes a display issue in the recovery summary window.

## What's new

- **Verified partial restores:** If the original Vault executable completes successfully and its validated JSON report lists skipped paths, the application now displays **VERIFIED PARTIAL RESTORE** rather than a clean success.
- **Detailed recovery results:** The summary shows recovered file and byte counts, skipped-path counts, and Vault's reasons for each skipped path. A valid report with no skipped paths still produces the normal success state; renamed and pruned entries alone do not trigger a partial-restore warning.
- **Updated status visuals:** Refreshed the visual indicators for backup scanning, locked recovery points, restore preparation, extended waits, active extraction, success, warnings, failures, and cancellation.
- **Report viewer fix:** Corrected overlapping text that could appear when scrolling the read-only recovery summary on Windows.
- **Automated checks:** Added regression coverage and continuous integration checks for Windows x64 builds.

## Safety and compatibility

This GUI works with the **unmodified official Vault recovery executable**. It does not implement file extraction or decryption. Backup discovery and inspection remain read-only, and restores still require explicit file selection, the `RESTORE` confirmation, and the preflight review. The GUI does not enable `--overwrite`.

The official `vault-windows-amd64.exe`, recovery keys, and passphrase files are **not included**. Obtain and verify the original executable separately.

## Validation

Go tests, Windows static checks, Windows test compilation, and the Windows x64 GUI build passed in GitHub Actions. A Windows recovery test using a classic backup containing a symbolic link confirmed partial-restore reporting and skipped-path details. The report scrolling fix was also visually verified on Windows.

The release includes an unsigned Windows x64 executable and a corresponding SHA-256 checksum. Verify the checksum before use. Version 1.0 remains available.
