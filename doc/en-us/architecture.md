# Architecture

Headless filesystem, local authorization and signed service update primitives. Callers own their service identifiers, privileged operations, trust anchors and protocol. Deny unknown callers and actions. Do not import a GUI, windowing library or application code.

## Installation and update

Each host supplies its allowlist, required files, release key and link-time signature policy. A configured second key requires both signatures. A malformed key, unreadable manifest or partial signature set fails closed. A development install can accept unsigned files only when both the build and installer permit it. The signing tool creates new key files exclusively and signs the exact serialized manifest. Package signatures use a separate host-supplied domain.

Use a protected installation directory. Check the recorded source before opening the bundle, reject linked paths and verify the target platform. Install only verified bytes under an open root. Prepare all outputs before renaming binaries. A failed replacement rolls back earlier renames in reverse order. Report rollback failures and retain recoverable backups. A transaction covers ordinary I/O errors. Power loss across multiple renames still requires recovery at startup.

## Sessions and identity

The kernel identifies each connection. An ordinary operator may use an allowed operation with a medium-integrity token. Elevated administration requires a separate check. Never grant owner operations to a group. A missing or unreadable application path alone cannot authorize data removal. Automatic retirement is opt-in and requires two separate confirmations of absence. Validate active sessions and bound messages before dispatching them to the host's native agent. Check both builds and persistence before a move. Verify the destination identity again before parking the source.
