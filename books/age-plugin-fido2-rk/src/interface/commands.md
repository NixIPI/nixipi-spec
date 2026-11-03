<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Commands

<!-- provenance pending -->

**RK-cli-a54c38** — The command-mode surface is exactly:

| Command | Does | Touch / UV |
|---|---|---|
| `generate` | creates a credential and prints its recipient | UV, plus one touch (two without `hmac-secret-mc`, and always two for a `--no-uv` default credential; always one for `--symmetric`) |
| `recipients` | rederives every credential's recipient | UV and/or touch, per credential kind present |
| `identity` | prints a universal identity constant | none; no device needed |
| `pinned-identities` | prints every credential's pinned identity | UV (credential management), no touch |
| `list` | lists credentials and free slots | UV (credential management), no touch |
| `delete` | deletes one credential | UV, no touch |
| `devices` | reports device selection | none |
| `--version` | prints version and build properties | none |
| `--help` | prints usage and every environment variable | none |

## generate

```
age-plugin-fido2-rk generate [--name LABEL] [--display-name TEXT] [--symmetric] [--no-uv] [--kem NAME]
                             [--native] [--identity] [--no-attestation]
                             [--attestation-roots FILE] [-o PATH [--force]]
```

| Flag | Effect |
|---|---|
| `--name LABEL` | the label, up to 25 bytes; without it, `generate` asks when it has a terminal, and an empty answer means no label |
| `--display-name TEXT` | replace the whole display name (see [Credentials](../format/credentials.md#userdisplayname)) |
| `--no-uv` | touch-only credential; asks for confirmation after a warning |
| `--kem NAME` | the KEM: `mlkem1024p384` (the default), `mlkem768x25519` or `x25519` (see [Credentials](../format/credentials.md#flags)) |
| `--symmetric` | a fresh secret per file; encrypting needs the key (see [Symmetric credentials](../format/symmetric.md)) |
| `--native` | also print the native recipient (UV credentials of kind `mlkem768x25519` or X25519 only) |
| `--identity` | also print the pinned identity |
| `--no-attestation` | skip attestation (see [Policy](../attestation/policy.md)) |
| `--attestation-roots FILE` | trust additional PEM roots for this run |

{{#option O-538b19}}

<!-- provenance pending -->

**RK-cli-5df208** — `--no-uv` prints a warning and requires confirmation before
anything touches the device. The warning states that anyone holding the key can
decrypt with a touch alone, and states the finding of spike
[`silent-hmac`](../reference/spikes.md#silent-hmac).

## recipients

```
age-plugin-fido2-rk recipients [--native] [--expect [RECIPIENT|FILE…]] [-o PATH [--force]]
```

`--expect` is specified in [Anchoring](../attestation/anchoring.md); without an
argument it finds the nearest `.sops.yaml`.

## identity

```
age-plugin-fido2-rk identity [--native] [-o PATH [--force]]
```

<!-- provenance pending -->

**RK-cli-219af9** — `identity` prints `AGE-PLUGIN-FIDO2-RK-1PE25CT`; with
`--native`, `AGE-PLUGIN-FIDO2-RK-1QYQSGJ26WG`. It needs no device.

## pinned-identities

```
age-plugin-fido2-rk pinned-identities [-o PATH [--force]]
```

## list, delete, devices

```
age-plugin-fido2-rk list
age-plugin-fido2-rk delete LABEL|CREDENTIAL-ID-PREFIX
age-plugin-fido2-rk devices
```

## Output files

<!-- provenance pending -->

**RK-cli-e7fc88** — `generate`, `recipients`, `identity` and `pinned-identities`
accept `-o`/`--output PATH`, with `--force` to overwrite. It is the only way the
plugin writes a file (see [No persistence](../host/no-persistence.md)).

## Device choice

<!-- provenance pending -->

**RK-cli-48b375** — Every command that talks to a device accepts the same device
selection as plugin mode (see [Device
selection](../authenticator/device-selection.md)), including `FIDO2_TOKEN`.
