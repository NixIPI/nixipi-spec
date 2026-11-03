<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# User verification

How the plugin obtains user verification, and how it keeps a PIN from being lost
to a mistyped burst.

## Choosing the method

{{#quote Q-4bd70a}}

{{#quote Q-2d39df}}

<!-- provenance pending -->

**RK-ctap-4689c7** — The plugin chooses the UV method per device, before any
prompt, from the `uv` option in `authenticatorGetInfo`:

| `uv` option | Device | Method |
|---|---|---|
| `true` | built-in UV configured (a YubiKey Bio with fingerprints enrolled) | fingerprint |
| `false` | built-in UV capable, nothing enrolled | PIN, with a hint to enroll a fingerprint |
| absent | no built-in UV (a YubiKey 5) | PIN |

The choice is by capability, not by model, so other fingerprint keys behave the
same way.

**RK-ctap-3f8deb** — In fingerprint mode, the word "PIN" never appears in the
flow, with one exception: when built-in UV is blocked after too many failed
scans, the authenticator itself requires the PIN, and the plugin says so —
"fingerprint locked after too many failed attempts; enter the key's PIN to
unlock".

**RK-ctap-5a901d** — A failed scan (`CTAP2_ERR_UV_INVALID`) is reported as
"fingerprint not recognized (N tries left)", using `getUVRetries`, and the scan
is retried.

**RK-ctap-336206** — `AGE_FIDO2_RK_UV=auto|pin|builtin` overrides the choice.
The default is `auto`. `builtin` on a device without built-in UV is an error.

## Tokens

{{#option O-3ddcbb}}

{{#option O-2b0c3e}}

<!-- provenance pending -->

**RK-ctap-82be84** — The plugin obtains UV as a pinUvAuthToken, with
`getPinUvAuthTokenUsingUvWithPermissions` in fingerprint mode and
`getPinUvAuthTokenUsingPinWithPermissions` in PIN mode, scoped to RP ID
`age-plugin-fido2-rk`.

Both produce a token that marks the request as user-verified, so a PIN and a
fingerprint unlock the same with-UV secret. A credential created with the PIN
decrypts with a fingerprint, and the reverse.

{{#option O-6b7f78}}

**RK-ctap-4822e9** — A token serves a command until the plugin sends an
`authenticatorMakeCredential` or `authenticatorGetAssertion`, and never after
it. A command's first token carries every permission the command needs up to
that point — `mc` and `cm` for `generate`; `ga` for decrypting and for
encrypting to a symmetric recipient; `ga` and `cm` for `recipients`; `cm` for
`pinned-identities`, `list` and `delete` — and always the permissions RP ID
`age-plugin-fido2-rk`.

CTAP 2.1 requires the key to clear every permission of the token in use except
`lbw` after a makeCredential or getAssertion with user presence (§6.1.2 step
14.4, §6.2.2 step 9.4). A YubiKey 5 (firmware 5.8.0) does: once
`makeCredential` had used it, the creating token's `cm` brought
`CTAP2_ERR_PIN_AUTH_INVALID`. QEMU's CanoKey keeps the permissions (see
[`ctap-conformance`](../reference/spikes.md#ctap-conformance)).

{{#option O-c4cfd5}}

**RK-ctap-67fa65** — Each later request of a command that needs user
verification obtains a fresh token, with that request's permission alone, by its
own PIN entry or fingerprint scan:

- `generate`'s follow-up assertion on a key without `hmac-secret-mc` (`ga`);
- `generate`'s deletion of the credential it just created, when its attestation
  failed or a relay was detected (`cm`);
- each assertion after the first that a decryption's UV group needs;
- each UV symmetric recipient after the first that one encryption wraps to.

The PIN still exists only until its token has been obtained (see
[Memory](../host/memory.md)), so each of these asks for it again.

On a fingerprint key that means one scan per token, and the scan also counts as
the touch for the request it unlocks (RK-ctap-601c1c below). Bound to this RP, a
token can create, read and delete only this RP's credentials, so no token the
plugin holds can reach the user's other credentials on the key. CTAP 2.1 also refuses a
bound token the key-wide calls, the slot count and the list of relying parties
(spike [`canokey`](../reference/spikes.md#canokey)), so slot counts come from
`authenticatorGetInfo` instead.

**RK-ctap-601c1c** — A token obtained by built-in UV also counts as user
presence for the command that consumes it, so after a fingerprint scan the flow
never also says "touch your key".

CTAP 2.1 records user presence in a built-in-UV token (`userPresent`), which
spares the second touch. Spike [`bio-token`](../reference/spikes.md#bio-token)
found a YubiKey Bio (firmware 5.8.0) granting one fingerprint token with `mc`
and `cm`, and one with `ga`, neither request then waiting for a separate touch;
and a PIN and a fingerprint unlocking the same with-UV secret.

## PIN safety

A blocked FIDO PIN can only be cleared by a FIDO reset, and a reset destroys
every credential — and therefore every file encrypted only to them. The rules
below exist to make that hard to reach by accident.

{{#quote Q-c74521}}

<!-- provenance pending -->

**RK-ctap-2d9e8b** — Before prompting for a PIN, the plugin reads
`getPINRetries`. If `powerCycleState` is set, it does not prompt; it says
"replug your key; it blocks PIN entry after 3 wrong attempts" and fails.

After three consecutive wrong PINs the authenticator refuses further attempts
until it is power-cycled. That bounds a burst — sops starts one plugin process
per encrypted blob — to three spent retries per plug-in. Checking first stops
the later processes from prompting into a key that will refuse anyway.

**RK-ctap-49ce12** — After a wrong PIN, the plugin shows the retries left. It
prompts at most twice per run.

**RK-ctap-8de201** — When three or fewer retries remain, every PIN attempt
requires an explicit confirmation first. When two or fewer remain, the prompt
also warns: "a blocked FIDO PIN can only be fixed by a reset, which destroys
every credential and every file encrypted only to them".

Three is exactly the range in which one plug-in's worth of attempts could
exhaust the PIN for good.

**RK-ctap-7ac654** — `CTAP2_ERR_PIN_AUTH_BLOCKED` is reported as its own
condition ("replug your key"), never as a wrong PIN.

## No terminal

<!-- provenance pending -->

**RK-ctap-9083a9** — When a PIN is needed and no prompt can be shown — in plugin
mode, the client does not support `request-secret`; in command mode, there is no
controlling terminal — the plugin fails immediately with "PIN required but no
terminal". It never waits for input that cannot arrive.

**RK-ctap-2da578** — The plugin never accepts a PIN from a command-line flag or
an environment variable. Both are readable by other processes through
`/proc/<pid>/cmdline` and `/proc/<pid>/environ`.
