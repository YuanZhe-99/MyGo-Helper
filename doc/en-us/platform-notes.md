# Platform notes

## v0.1.0

Windows ARM64 exercised local process credentials, ordinary operator access, refusal cases and
signed service replacement with rollback. On Debian ARM64 under WSL, an isolated mount namespace
ran `systemd-creds` against a temporary store and installed a signed test service in a disposable
root. No privileged service was installed on the host. Darwin ARM64 was cross-compiled locally.

The first Windows race run found an invalid pointer conversion in the SID sub-authority API.
The client now reads the canonical `S-1-16-<RID>` label and rejects any other form. The first
macOS run exposed a system alias in the temporary directory path. Only the fixture resolves
that alias. Service paths with linked ancestors remain blocked.
