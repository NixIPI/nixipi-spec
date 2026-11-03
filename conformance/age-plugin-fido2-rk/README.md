<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# age-plugin-fido2-rk conformance suite

The executable half of the book in `books/age-plugin-fido2-rk/`, specified in
its Conformance chapter. Everything here uses the Go standard library alone and
shares no code with any implementation.

| Path | What it is |
|---|---|
| `testdata/vectors/` | language-agnostic JSON vectors |
| `vectors/` | their generator: `go run ./vectors -age-keygen PATH`, or `-check` to compare |
| `mock/`, `cmd/age-plugin-fido2-rk-mock/` | the mock authenticator, over the test seam |
| `harness/` | the black-box harness |

## Running it

From an implementation's flake:

```nix
checks.conformance = nixipi-spec.lib.age-plugin-fido2-rk.conformance {
  inherit system;
  release = self.packages.${system}.default;
  test = self.packages.${system}.test;
};
```

By hand: `age-plugin-fido2-rk-harness -release BIN -test BIN -vectors
testdata/vectors -path PATH`, with age and rage on `PATH`.

## The mock

`age-plugin-fido2-rk-mock -socket KEY.sock -control CONTROL.sock [-pin PIN]`
serves one authenticator on `KEY.sock`, which an implementation's test build
reaches through `AGE_FIDO2_RK_MOCK`, prints `ready`, and takes JSON-lines
requests on `CONTROL.sock`, answering each with `{"state": …}` or `{"error":
…}`:

| `op` | Fields |
|---|---|
| `configure` | `pin`, `noPin`, `pinRetries`, `builtinUv` (`absent`, `enrolled`, `none`), `uvRetries`, `alwaysUv`, `hmacSecretMc`, `reportSlots`, `slots`, `versions`, `aaguid` (hex), `firmware`, `forgeAssertionSig`, `skewSecondOutput` |
| `touch` | `mode`: `auto`, `hold` (until `release` or a cancel) or `timeout` |
| `release` | — |
| `scans` | `results`: fingerprint scans to come, `true` for a match |
| `attester` | `fmt` (`packed` or `none`), `key` (PKCS #8, base64), `chain` (DER, base64); no `key` with `packed` is self attestation |
| `credential` | `credential`: `rpId`, `userId`, `name`, `displayName`, `credProtect`, and `outputUv`/`outputUp` to return as the `hmac-secret` output for any salt |
| `powercycle` | — |
| `state` | — |

The state reports the CTAP commands received, the `CTAPHID_CANCEL` packets
counted, whether a touch is being waited for, the PIN retries, and the
credentials.
