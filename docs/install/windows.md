# Install on Windows

`windows/amd64` and `windows/arm64`. Windows 10 or 11, PowerShell 5.1 or 7. No administrator rights needed.

## PowerShell installer

```powershell
irm https://ambierhq.com/skigard/install.ps1 | iex
```

Installs the latest release to `%LOCALAPPDATA%\Programs\skigard` (or the directory in `SKIGARD_INSTALL_DIR`) after checking `checksums.txt`, and adds it
to your user `PATH`. Open a new terminal afterwards. Pin a version with `$env:SKIGARD_VERSION = "v0.6.0"` first.

## Scoop

The bucket is live and updated by the release workflow, but it has not been tested by hand on Windows yet.

```powershell
scoop bucket add ambierhq https://github.com/ambierhq/scoop-bucket
scoop install skigard
```

## Go

```powershell
go install github.com/ambierhq/skigard/cmd/skigard@latest
```

## Notes

- The binary is not code-signed (there is no code-signing certificate and none is planned for now), so SmartScreen may warn on a direct download. Scoop and
  the installer verify the SHA-256 of what they download.
- `approve` reads the console (`CONIN$`), so it works with redirected streams and refuses without a console.
- Automated `review` is disabled on Windows; use `skigard review NAME --manual` or run skigard in WSL.
- Installs are copies, not symlinks. Run `skigard sync --installed` after approving a new version (plain `skigard sync` installs every approved skill at user scope).
- Files live in `%APPDATA%\skigard` and `%LOCALAPPDATA%\skigard`.

Details and caveats: [Windows notes](../windows.md). Next: [Getting started](../getting-started.md).
