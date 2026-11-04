<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Hardening your system

The plugin keeps its own secrets off disk (see [Host
security](../host/index.md)). age, sops and your editor hold the same secrets
and the plaintext, and the plugin cannot protect them. These settings can.

Encrypt swap with a key discarded at every boot:

```nix
swapDevices = [{
  device = "/dev/disk/by-partuuid/…";
  randomEncryption.enable = true;
}];
```

If you hibernate, put swap inside LUKS instead, or use zram only:

```nix
zramSwap.enable = true;
```

Keep no core dumps on disk:

```nix
systemd.coredump.settings.Coredump.Storage = "none";
```

Keep `/tmp` in RAM, since `sops edit` writes the plaintext to `$TMPDIR` for your
editor:

```nix
boot.tmp.useTmpfs = true;
```

For your editor, disable swap, undo and backup files for anything under your
secrets directories. In Vim, for example:

```vim
autocmd BufRead,BufNewFile */secrets/* setlocal noswapfile noundofile nobackup nowritebackup
```

These are recommendations. The plugin never changes your system configuration.
