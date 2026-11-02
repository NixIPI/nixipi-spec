<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Host security

What the plugin guarantees about the machine it runs on. The [threat
model](../foundations/threat-model.md) explains why: the hmac output is
long-term private key material, and it passes through host memory on every
decryption.

- [No persistence](no-persistence.md) — nothing written unless the user names
  the file, and never a secret.
- [Memory](memory.md) — where secrets live while the process runs, and how they
  are erased.
- [Process hardening](process-hardening.md) — no core dumps, no same-user
  inspection, a kernel-enforced sandbox.
- [Beyond the plugin](beyond-the-plugin.md) — what only the system can protect,
  and the hardening this book recommends for it.

These guarantees are Linux guarantees. [Windows](../platforms/windows.md) cannot
give them, which is one reason its credentials would be separate ones.
