<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Beyond the plugin

The plugin can only protect its own process. The programs around it hold the
same secrets, and some of them write to disk.

- **age, rage and sops hold the file key and the PIN** in their own memory, and
  the plaintext goes wherever the user points them.
- **`sops edit` writes the decrypted plaintext to `$TMPDIR`** for `$EDITOR`.
  Editors add swap, undo and backup files of their own.
- **Swap, hibernation images and core dumps** capture whatever was in memory,
  from any of these programs.

<!-- provenance pending -->

**RK-host-7836ba** — The README carries a "Hardening your system" section with a
NixOS configuration that addresses these. The plugin recommends; it never
changes system configuration.

The recommendations, and what the dev machine showed when checked:

| Concern | Recommended | Dev machine |
|---|---|---|
| Swap | encrypted swap (`randomEncryption.enable = true`, or LUKS swap if you hibernate), or zram only | an unencrypted swap partition |
| Core dumps | `systemd.coredump.settings.Coredump.Storage = "none"` | stored on disk |
| Temporary files | `boot.tmp.useTmpfs = true` | `/tmp` is not tmpfs |
| Editors | no swap, undo or backup files for secrets | — |

These are the only measures that also protect age, sops and the editor. The
[hardening guide](../guides/hardening.md) shows the configuration.
