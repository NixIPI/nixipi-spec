<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Security

age-plugin-fido2-rk holds the keys to encrypted files. A flaw that exposes a
credential's secret, writes secret material anywhere, lets a credential be used
where its platform set forbids, or lets a rogue device pass attestation is
exactly what this project exists to prevent, and reports of one are wanted.

## Reporting a vulnerability

**Please do not open a public issue, and do not file anything on the GitHub
mirror when it exists.**

1. **Encrypt your report to the key below** and send it to the address bound to
   that key. This is the route.
2. **If you cannot use GPG**, send a plaintext message saying that you have a
   vulnerability to report, why GPG was not usable for you, and asking which
   channel to use instead — the GitHub mirror's private vulnerability reporting
   when it exists, a confidential GitLab issue, or whatever else works for you.
   **Put no details of the flaw in that message.** It exists to arrange a
   channel, not to carry the report.

A confidential GitLab issue is private to project members, which is a weaker
guarantee than a message only the key holder can decrypt. That is why it is a
channel to agree on rather than a channel to publish.

## The key

**Verify the fingerprint before encrypting.** The armored block is a
convenience; the fingerprint is what you check.

| | |
|---|---|
| Identity | `Jaxxen <gpg@jaxxen.dev>` |
| Primary key | `ed25519/D8710AD2EA39E1B3` — sign, certify |
| Fingerprint | `C399 8157 5038 63E7 D99C  5ECA D871 0AD2 EA39 E1B3` |
| Encryption subkey | `cv25519/3A21F40FF3B384B8` |
| Subkey fingerprint | `6D72 1973 A40B EE90 9521  9069 3A21 F40F F3B3 84B8` |

```
-----BEGIN PGP PUBLIC KEY BLOCK-----

mDMEaqsNkhYJKwYBBAHaRw8BAQdATTiO70n1VlE2bKtubeqDmVAifh2KI936cD6S
Bm5JWuC0F0pheHhlbiA8Z3BnQGpheHhlbi5kZXY+iI4EExYKADYWIQTDmYFXUDhj
59mcXsrYcQrS6jnhswUCaqsNkgIbAwQLCQgHBBUKCQgFFgIDAQACHgECF4AACgkQ
2HEK0uo54bPBEgD/UscnAqFr1KOo0amQnTSnkSKMhF0Gm/Xi8PXlR7gAqg4BAMV5
dGbKDYYL3h3r2gdXYrZVsg9lhCDag1yRUhw7g3sLuDgEaqsNkhIKKwYBBAGXVQEF
AQEHQIv3ChF/fz6zjwmB3B8UUBNOBK+pEIC0lxtAZM1WYjFdAwEIB4h4BBgWCgAg
FiEEw5mBV1A4Y+fZnF7K2HEK0uo54bMFAmqrDZICGwwACgkQ2HEK0uo54bNFkwEA
mYT2B0upMNVXIpK2c5QJ1poV44VZ71mElp78a9q+w84A+wVABZ8hgPItsR11Xw0+
QkKujL2XN8rqBSJBQpDD8jUB
=slx2
-----END PGP PUBLIC KEY BLOCK-----
```

**Take the current key from the live repository**, not from a copy you saved
earlier — <https://gitlab.com/nixipi/nixipi-spec>. Replacing this key is a
specification change, published in a commit signed with the author's SSH
commit-signing key, as every commit in this repository is. If the key here has
changed in a commit that is not signed that way, treat it as a reason for
suspicion and consider whether the account could have been compromised.

## What to expect

**There is no time-to-resolution commitment, and this section will not invent
one.** age-plugin-fido2-rk is unpaid work by one person and has no user base
beyond its author. Reports get a best effort. The reason to expect a fix anyway
is that the author uses it every day, so a flaw here is a flaw in their own
secrets. If the plugin gains real adoption, a firmer commitment will be made
rather than assumed.

**No version is supported, because none has been released.** The plugin is
pre-implementation. A supported-version policy arrives with the first release.

## Disclosure

A report stays private for **90 days from receipt, or until a fix ships,
whichever comes first**. After that you are free to publish, whatever state the
fix is in. The clock binds the maintainer, not you.

## Credit and the record

Every fixed flaw gets a published GitLab security advisory, a CVE requested from
MITRE, and an entry in the project's changelog. The advisory and the changelog
entry **name you**, unless you would rather they did not — say so and they will
not.

## What counts as a vulnerability

Anything that breaks a guarantee in the specification's threat model or host
security chapters: a credential's secret exposed, secret material written
anywhere, a credential used on a platform its set forbids, a rogue device
passing attestation, or a recipient that does not decrypt with its credential.

Out of scope: malware already running as the user while the key is plugged in, a
host compromised during a decryption, a genuine authenticator failing to keep
its own secrets, and the costs the specification already accepts. The threat
model is the full boundary and it governs:
`docs/src/foundations/threat-model.md` in the repository.

The disclosure process itself is specified in the book, under Method → Security
disclosure.
