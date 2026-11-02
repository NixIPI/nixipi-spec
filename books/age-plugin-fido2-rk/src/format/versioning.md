<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Versioning and the format freeze

Files encrypted today must decrypt in ten years, with whatever version of the
plugin exists then.

<!-- provenance pending -->

**RK-format-ee76ed** — From the first specification release
(`age-plugin-fido2-rk-v1.0`, see [Releases](../engineering/releases.md)), the
following are frozen: the RP ID, the salt, every HKDF `info` string, the
`user.id` layout and flag assignments, the platform-set rendering, the
recipient, stanza and identity encodings, and the identity constants.

**RK-format-b96d2d** — A change to anything frozen introduces a new version: a
new version byte in `user.id`, recipients and identities, a new stanza version
argument, and new `/v2/` `info` strings. Every earlier version remains
decryptable by every later conformant implementation.

**RK-format-e855a1** — Until the first specification release, the format may
change without a version bump. No file encrypted with an implementation of an
unreleased specification is promised to decrypt with a later one.

The display name is not part of the format. It is informational, and changing
its wording in a later release does not affect any existing credential's keys.

## Test vectors

{{#quote Q-04766e}}

<!-- provenance pending -->

**RK-format-1ec65c** — Every encoding and derivation in this part has test
vectors in the conformance suite's `testdata/vectors/`
(`conformance/age-plugin-fido2-rk/testdata/vectors/` in the NixIPI spec), as
language-agnostic JSON: hmac output and flags to seed, key pair or scalar, to
recipient, to stanza; identity encodings; `user.id` and display-name encodings;
platform-set rendering; symmetric sealing. They are part
of the [conformance suite](../engineering/conformance.md), generated
independently of any implementation, and frozen with the format.

They exist for two readers: the conformance harness, and anyone reimplementing this
format — including the author's separate Android app, which uses this plugin as
its reference implementation.
