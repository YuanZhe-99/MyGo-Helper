# Platform notes

## v0.1.0

Windows ARM64 exercised local process credentials, ordinary operator access, refusal cases and
signed service replacement with rollback. On Debian ARM64 under WSL, an isolated mount namespace
ran `systemd-creds` against a temporary store and installed a signed test service in a disposable
root. No privileged service was installed on the host. Darwin ARM64 was cross-compiled locally.

CI targets Linux, Windows and macOS. Cross-compilation only checks build compatibility. Record device and OS evidence separately.
