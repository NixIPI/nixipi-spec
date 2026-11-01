<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Backup, rotation and loss

## The key is the only copy

A credential lives on one security key and cannot be copied off it. Lose the
key, or reset its FIDO application, and every file encrypted *only* to that
credential is gone. Plan for it from the first `generate`.

## Backup

Encrypt every file to at least two recipients:

- **A second security key.** Run `generate` on it and add its recipient
  everywhere you add the first. This is the recommended setup.
- **An offline age key.** `age-keygen -pq` makes a post-quantum key; print its
  recipient into your recipient lists and keep the identity file somewhere
  offline. A post-quantum recipient keeps the file post-quantum; a classic one
  would make every file it protects only as strong as the classic key.

With sops, list both recipients in `.sops.yaml` and run `sops updatekeys` on
existing files.

## Rotation

1. `generate` a new credential (on the same key or a new one).
2. Add its recipient to your recipient lists and `.sops.yaml`.
3. Re-encrypt: `sops updatekeys secrets/*.yaml`, or decrypt and re-encrypt age
   files.
4. Remove the old recipient, and `age-plugin-fido2-rk delete <label>` the old
   credential.

## A lost key

Decrypt with the backup — the other key or the offline identity — and rotate as
above, generating a replacement credential on a new key. Anything that had only
the lost key as a recipient cannot be recovered.

## Moving to a new key

Credentials cannot be moved between keys. Generate on the new key and rotate.

## Changing a key's settings

- **Changing the PIN** does not affect any credential's secret.
- **Turning on `alwaysUv`** strands every `--no-uv` credential on that key: they
  can never produce their secret again there. The plugin refuses to create
  `--no-uv` credentials while it is on, and names it when decryption fails.
- **A FIDO reset** destroys every credential on the key.
