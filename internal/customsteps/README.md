# External step contract, version 2

Put a TOML file in the `steps.d` directory beside `config.toml`. Use
`omega config path` to locate it. Each step needs a unique ID that starts
with a letter or digit and contains only ASCII letters, digits, dots,
underscores and hyphens. Built-in IDs are reserved.

```toml
[[steps]]
version = 2
id = "external-example"
name = "Check Go"
command = "go version"
category = "check"
risk = "read-only"
requires = "go"
capabilities = ["run", "detect"]
permissions = ["shell"]
# signature = "paste the hex signature here"
```

Every step declares `run` and `shell`. Pair `detect` with `requires` to
check for an executable without running the command. Optional `os` values
are `darwin`, `linux` and `windows`. Declare `write`, `network` and `admin`
when applicable. These declarations describe access and do not sandbox a
shell. Admin steps request confirmation. Omega can raise the declared risk
or block a command. Simulation only displays the planned command.

Keep a private random key in `steps.key` beside the configuration. Prefer
32 random bytes encoded as hex and owner-only permissions. Review the
entire manifest before signing. With one step per file, run
`omega steps sign --file example.toml`, add the output as the signature,
then run `omega steps verify example.toml`. The HMAC-SHA256 covers the
parsed step fields except the signature, including the version and ordered
lists. Comments and formatting have no effect. Any shared key holder can
sign. The signature does not cover external programs or files they read.

Append a signature on its own line in `steps.revoked` beside the configuration
to reject that signature during verification and subsequent loading. Rotate
the key to invalidate all signatures. Version 2 always requires a key.
Legacy steps omit the version and sign only ID and command. Local unsigned
legacy steps and hooks are available only without a key. Hooks have no
signed representation. Unknown versions and unknown TOML fields fail.

From the repository root run
`GOMAXPROCS=2 go test ./internal/customsteps ./internal/cli -run Contract`
to check detection, simulation, cancellation, output, mutation and revocation
using an isolated configuration and a harmless command.
