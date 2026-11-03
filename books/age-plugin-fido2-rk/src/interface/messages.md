<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Messages and errors

{{#quote Q-a022a1}}

{{#option O-688ae0}}

{{#quote Q-710cd3}}

{{#option O-26588a}}

{{#option O-19fe94}}

<!-- provenance pending -->

**RK-cli-d3d941** — Every message, prompt and warning line starts in lower case
and ends without a full stop, following age's convention for plugin messages.
Two sentences in one message are joined with a semicolon. Proper names,
acronyms such as PIN and UV, and quoted text keep their own case.

**RK-cli-5bf62a** — Every error is followed by a line beginning `hint:` that
names the command, flag or action that addresses it.

```
error: no free resident-credential slots on Yubico YubiKey OTP+FIDO+CCID
hint:  age-plugin-fido2-rk list / delete, or ykman fido credentials list
```

{{#option O-c9daba}}

**RK-cli-a0c2b5** — A hint that names a tool chooses it by the authenticator's
HID product name: `ykman` commands for a key whose product name begins
`Yubico `, `fido2-token` commands for other keys where `fido2-token` can do the
job, and a plain description of the action otherwise.

| Action | Yubico | Other keys |
|---|---|---|
| set a PIN | `ykman fido access change-pin` | `fido2-token -S <device>` |
| turn off `alwaysUv` | `ykman fido config toggle-always-uv` | "turn off alwaysUv with your key's vendor tool" |
| list credentials | `ykman fido credentials list` | `fido2-token -L -k age-plugin-fido2-rk <device>` |
| enroll a fingerprint | `ykman fido fingerprints add` | "enroll a fingerprint with your key's vendor tool" |

This mirrors how [user verification](../authenticator/user-verification.md)
already adapts to fingerprint keys: the plugin speaks to the key in front of it.

**RK-cli-66429c** — An operation that needs one touch says `touch your key…`. An
operation that is known to need more than one numbers each prompt and states its
purpose, in the form `[n/N] touch your key to <purpose>…`. A decryption that
may stop after its first assertion states the purpose without numbering:

| Operation | Prompts |
|---|---|
| `--no-uv` `generate` | `[1/2] touch your key to create the credential…`, `[2/2] touch your key to derive the touch-only key…` |
| UV `generate` without `hmac-secret-mc` | `[1/2] touch your key to create the credential…`, `[2/2] touch your key to derive the key…` |
| `recipients` on a key holding both kinds | `[1/2] touch your key to read PIN-protected credentials…`, `[2/2] touch your key to read touch-only credentials…` |
| a decryption with both assertion groups | `touch your key to read touch-only credentials…`, then, only if that yields no file key, `touch your key to read PIN-protected credentials…` |
| a decryption needing several assertions in one group (more than two salts) | `[n/N] touch your key to read PIN-protected credentials…` (or `touch-only`) for each |
| encrypting to several symmetric recipients | `[n/N] touch your key to encrypt to <label or credential-ID prefix>…` for each |

**RK-cli-3ca1cf** — The user-verification prompt always comes before "touch your
key". A PIN is entered before the authenticator starts waiting for a touch, so
the user is never asked to touch first and type afterwards.

**RK-cli-a26641** — In fingerprint mode the text says "scan your fingerprint",
and the word "PIN" appears only when the authenticator itself requires the PIN
(see [User verification](../authenticator/user-verification.md)).

**RK-cli-d63c8b** — Every printed recipient is accompanied by its fingerprint.

**RK-cli-718f89** — Device references name the product and the hidraw path, for
example `Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)`.

The full wording of each interaction is in [Transcripts](transcripts.md).
