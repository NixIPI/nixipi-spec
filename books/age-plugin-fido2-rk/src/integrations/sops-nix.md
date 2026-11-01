<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# sops-nix

{{#quote Q-96f3df}}

<!-- provenance pending -->

**RK-integ-13ea63** — sops-nix is in scope as a workflow: a plugin recipient as
the administrator's key in `.sops.yaml`, next to the hosts' keys, with secrets
created, edited and rekeyed (`sops updatekeys`) using the sops CLI. That is
plain sops, and [sops](sops.md) applies.

Hosts decrypt their secrets at boot with their own host keys, as usual. A
[symmetric](../format/symmetric.md) administrator key works too, but every `sops
updatekeys` after adding a host then needs the administrator's key.

**RK-integ-4da166** — Decryption by sops-nix at activation — at boot, or by its
home-manager user service at login — is out of scope. The README says so, and
recommends a host age key for secrets that must decrypt unattended, with the
plugin's recipient as the human administrator's copy.

Activation runs with nobody at a terminal, so there is no one to type a PIN, and
the key's availability that early in boot is uncertain.

**RK-integ-9e2422** — Host keys converted with `ssh-to-age` are classic. The
README states that a `.sops.yaml` mixing a post-quantum plugin recipient with
classic host keys protects its files only as well as the classic keys, unless
the hosts also use post-quantum (`age1pq1…`) keys.
