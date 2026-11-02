<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# age and rage

{{#quote Q-5269c6}}

<!-- provenance pending -->

**RK-integ-4dbc6e** — The plugin works with age 1.1 or later for `-j`, and with
rage, through the standard age plugin protocol. Both find it as
`age-plugin-fido2-rk` on `PATH`.

The protocol does not depend on the language either side is written in, and the
plugin performs all of the cryptography itself. So rage can encrypt to
`age1fido2-rk1…` recipients, post-quantum ones included, whether or not rage
itself supports ML-KEM.

**RK-integ-8ade63** — Native post-quantum recipients (`age1pq1…`) need native
ML-KEM support in whichever client *encrypts*: age 1.3 or later.

**RK-integ-e3e095** — The interoperability tests run real `age` and `rage`
binaries against the plugin, and record:

- that rage's `-j fido2-rk` works;
- that rage passes PIN prompts through (`request-secret`), as it already does
  for age-plugin-yubikey;
- which age and rage versions enforce the `postquantum` label for plugin
  recipients.

The README states the minimum versions those tests establish.

**RK-integ-5cf37d** — Encrypting to a [symmetric
recipient](../format/symmetric.md) needs the plugin, the key and the client's
support for plugin prompts during encryption, in age and in rage alike. Spike
[`encrypt-prompts`](../reference/spikes.md#encrypt-prompts) found both passing
them through.

## Usage

Encrypting needs no key:

```
age -R recipients.txt -o file.age file
```

Decrypting needs no identity file, with either implementation:

```
age -d -j fido2-rk file.age
rage -d -j fido2-rk file.age
```
