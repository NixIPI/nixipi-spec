<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Environment

## Variables

{{#quote Q-33b89a}}

<!-- provenance pending -->

**RK-cli-8735ba** — The plugin reads exactly these environment variables:

| Variable | Default | Effect |
|---|---|---|
| `FIDO2_TOKEN` | unset | use this hidraw path and no other device (same name as -hmac, for familiarity) |
| `AGE_FIDO2_RK_UV` | `auto` | user-verification method: `auto`, `pin` or `builtin` |
| `AGE_FIDO2_RK_TIMEOUT` | `30s` | bound on every wait for the authenticator: `<n>s`, `<n>m`, or a bare `<n>` meaning seconds |
| `AGE_FIDO2_RK_DEBUG` | unset | `1` enables the debug log |
| `AGE_FIDO2_RK_MLOCKALL` | unset | `1` requests `mlockall` (see [Memory](../host/memory.md#whole-process-locking)) |

`AGE_FIDO2_RK_MOCK` exists only in test builds (see [the test
seam](../engineering/conformance.md#the-test-seam)).

**RK-cli-83ef83** — `--help` and the README list every variable above.

**RK-cli-03c757** — `AGE_FIDO2_RK_TIMEOUT` accepts a positive whole number
followed by `s` (seconds) or `m` (minutes), or a bare positive whole number,
which means seconds. Any other value is a usage error.

**RK-cli-6d73ed** — No variable carries a secret, and none can make the plugin
write a file.

## Debugging

<!-- provenance pending -->

**RK-cli-cceddc** — With `AGE_FIDO2_RK_DEBUG=1`, the plugin writes a structured
log to standard error: device enumeration and selection decisions, CTAP command
codes and status codes, credential validation decisions, and the sandbox state.

**RK-cli-af8f9a** — The debug log never contains a PIN, an hmac output, a
derived key, a token, a file key, or any decrypted PIN-protocol payload. A test
asserts this with the canary run (see [Testing](../engineering/testing.md)).

## Exit codes

{{#option O-ad2bb2}}

<!-- provenance pending -->

**RK-cli-c9219f** — In command mode the plugin exits with 0 on success, 1 on
error, 2 on a usage error, and 130 when canceled. In plugin mode, exit status
follows the age plugin framework, except that cancellation exits 130.

## Version

<!-- provenance pending -->

**RK-cli-40a1f9** — `--version` prints the version, the specification revision
the implementation conforms to, and whether the binary was built with
`runtimesecret`, for example
`age-plugin-fido2-rk v1.0.0 (age-plugin-fido2-rk-v1.0, pure Go, runtimesecret:
on)`.
