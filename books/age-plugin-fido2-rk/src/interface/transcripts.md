<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Transcripts

The text of each interaction. These are the targets of the golden tests (see
[Testing](../engineering/testing.md)), run against the mock authenticator.

{{#option O-49254c}}

<!-- provenance pending -->

**RK-cli-ee6feb** — Each transcript below is normative for its lines, their
order, and their wording, except: device names, paths, counts, dates, versions,
labels, recipients and fingerprints vary with the run; whatever prefix the
client puts on a plugin message is normalized to `age: fido2-rk: `; and long
recipients are shortened here with `…`.

**RK-cli-288114** — Every transcript in this chapter has a golden test, and the
golden tests cover nothing this chapter does not show.

## generate on a YubiKey 5

```
$ age-plugin-fido2-rk generate --name laptop
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "laptop - Age - Linux - PQ1024"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico (fw 5.8.0) ✓
✓ created "laptop" (86 slots left)

age1fido2-rk1qvqs…3xk9w2
fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1

decrypt with:   age -d -j fido2-rk FILE
sops key line:  export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
backup:         this key is the only copy of this credential; add a second key
                (age-plugin-fido2-rk generate on another YubiKey) or an offline
                age1pq1… recipient, and encrypt to both
```

## generate without --name

```
$ age-plugin-fido2-rk generate
label (optional, up to 25 bytes):
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "Age - Linux - PQ1024"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico (fw 5.8.0) ✓
✓ created credential 7c2e90… (85 slots left)
…
```

A credential without a label is named by a credential-ID prefix.

## generate on a YubiKey Bio

```
$ age-plugin-fido2-rk generate --name travel
using Yubico YubiKey Bio Series - FIDO Edition (/dev/hidraw5)
display name: "travel - Age - Linux - PQ1024"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
scan your fingerprint…
attestation: Yubico (fw 5.7.4) ✓
✓ created "travel" (24 slots left)

age1fido2-rk1qvqs…m7d0q4
fp: 4be2 90d7 1a6c f3e8 0d55 b2c9 7e14 a083
…
```

No "PIN", and no "touch your key" after the scan.

## generate --no-uv

```
$ age-plugin-fido2-rk generate --name ci-touch --no-uv --kem x25519
warning: --no-uv means anyone holding this key can decrypt with a touch alone
         a touch is still needed: a YubiKey 5 (firmware 5.8.0) refuses hmac-secret
         without one; other keys may differ
continue? [y/N] y
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "ci-touch - Age - Linux - X25519 - no-UV"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
[1/2] touch your key to create the credential…
[2/2] touch your key to derive the touch-only key…
attestation: Yubico (fw 5.8.0) ✓
✓ created "ci-touch" (84 slots left)

age1fido2-rk1qyqs…c8hh0r
fp: 2e8f a4c3 6d09 b71e 58fa 0c3d e692 47a1
```

The PIN is asked for even here, because creating a resident credential requires
it. The second touch derives the touch-only secret (see [Generating a
credential](../authenticator/generate.md#obtaining-the-secret)).

## generate --symmetric

```
$ age-plugin-fido2-rk generate --name vault --symmetric
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "vault - Age - Linux - Sym"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico (fw 5.8.0) ✓
✓ created "vault" (82 slots left)

age1fido2-rk1qyp…k3m8sa
fp: 51d8 0c7a e2b4 9f13 6a0e d47c 28b9 f305

encrypting to this recipient needs this key, a touch and your PIN, every time
decrypt with:   age -d -j fido2-rk FILE
```

## Encrypting

```
$ age -R recipients.txt -o notes.age notes.txt
$ age -R recipients.txt -r age1qz5…classic -o x.age x.txt
age: error: incompatible recipients: can't mix post-quantum and classic recipients
```

## Encrypting to a symmetric recipient

```
$ age -r age1fido2-rk1qyp…k3m8sa -o vault.age notes.txt
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
enter PIN for Yubico YubiKey OTP+FIDO+CCID, then touch it ••••••
age: fido2-rk: touch your key…
```

```
$ age -r age1fido2-rk1qyp…k3m8sa -o vault.age notes.txt
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
age: error: credential 7c2e90… is not on Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
hint:  plug in the key that holds 7c2e90…
```

Decrypting a file encrypted to a symmetric recipient looks exactly like
decrypting any other.

## Decrypting on a YubiKey 5

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
enter PIN for Yubico YubiKey OTP+FIDO+CCID, then touch it ••••••
age: fido2-rk: touch your key…
my secret notes
```

## Decrypting a file for a touch-only and a PIN-protected credential

```
$ age -d -j fido2-rk shared.age
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
age: fido2-rk: touch your key to read touch-only credentials…
my shared notes
```

The touch-only credential opened the file, so the PIN was never asked for.

## Decrypting on a Bio, with a missed finger

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: using Yubico YubiKey Bio Series - FIDO Edition (/dev/hidraw5)
age: fido2-rk: scan your fingerprint…
age: fido2-rk: fingerprint not recognized (2 tries left)
age: fido2-rk: scan your fingerprint…
my secret notes
```

## Encrypting to several symmetric recipients on a Bio

rage serves all of a plugin's recipients from one process, so each symmetric
recipient after the first takes a scan of its own:

```
$ rage -R vaults.txt -o vault.age notes.txt
using Yubico YubiKey Bio Series - FIDO Edition (/dev/hidraw5)
[1/2] scan your fingerprint to encrypt to 7c2e90…
[2/2] scan your fingerprint to encrypt to 41be07…
```

## Decrypting with two keys plugged in

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: 2 keys found; touch the key you want to use…
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
enter PIN for Yubico YubiKey OTP+FIDO+CCID, then touch it ••••••
age: fido2-rk: touch your key…
my secret notes
```

## Ctrl+C

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: touch your key…
^C
age: fido2-rk: canceled; key released
```

## No matching credential

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: touch your key…
age: fido2-rk: no credential on Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4) opens this file
age: error: no identity matched any of the recipients
```

## list

```
$ age-plugin-fido2-rk list
PIN: ••••••
LABEL      CREATED     AGE    UV   KEM     PLATFORMS       ATTESTED  CRED-ID
laptop     2026-10-18  2d     yes  PQ1024  Linux           yes       9f3a1c…
ci-touch   2025-03-02  1y 7m  no   X25519  Linux           yes       41be07…
-          2026-10-20  0d     yes  PQ1024  Linux           yes       7c2e90…
83 slots free
```

## recipients

```
$ age-plugin-fido2-rk recipients
PIN: ••••••
[1/2] touch your key to read PIN-protected credentials…
[2/2] touch your key to read touch-only credentials…
laptop   not attestation-checked: compare with a recipient you published, or use --expect
  fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1
  age1fido2-rk1qvqs…3xk9w2
…
```

Two touches are needed when the key holds touch-only credentials as well as
PIN-protected ones.

```
$ cd ~/infra/secrets && age-plugin-fido2-rk recipients --expect
reading expected recipients from ~/infra/.sops.yaml
PIN: ••••••
touch your key…
laptop   ✓ matches attested recipient (from ~/infra/.sops.yaml)
  fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1
  age1fido2-rk1qvqs…3xk9w2
7c2e90…  no match in ~/infra/.sops.yaml
  fp: 5e08 b3f1 9c27 d460 1a8e 7f35 c2b9 0d6e
  age1fido2-rk1qvqs…m7h4ty
```

## delete

```
$ age-plugin-fido2-rk delete ci-touch
PIN: ••••••
delete "ci-touch - Age - Linux - X25519 - no-UV"? files encrypted only to it become unrecoverable [y/N] y
✓ deleted
```

## devices

```
$ age-plugin-fido2-rk devices
/dev/hidraw4   Yubico YubiKey OTP+FIDO+CCID   fw 5.8.0   rk hmac-secret hmac-secret-mc   PIN set   87 slots free   ← selected
```

## identity and sops

```
$ age-plugin-fido2-rk identity
AGE-PLUGIN-FIDO2-RK-1PE25CT

$ export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
$ sops edit secrets.yaml
enter PIN for Yubico YubiKey OTP+FIDO+CCID, then touch it ••••••
```

sops shows none of the plugin's messages, so the PIN prompt is all that appears
before the editor opens.

## Errors

On a Yubico key, hints name `ykman`; on other keys they name `fido2-token` or
describe the action (see [Messages and errors](messages.md)).

```
$ age-plugin-fido2-rk generate
error: Yubico YubiKey OTP+FIDO+CCID has no PIN set and no fingerprint enrolled
hint:  set a PIN with `ykman fido access change-pin`
```

```
$ age-plugin-fido2-rk generate
error: no free resident-credential slots on Yubico YubiKey OTP+FIDO+CCID
hint:  age-plugin-fido2-rk list / delete, or ykman fido credentials list
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: key is still busy with an interrupted request; touch it once to clear it, or wait ~30s
```

```
$ age -d -j fido2-rk ci.age
age: fido2-rk: a touch-only credential can't be decrypted while the key forces UV (alwaysUv)
age: fido2-rk: hint:  turn off alwaysUv with `ykman fido config toggle-always-uv`
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: 3 PIN tries left before the key's PIN locks for good
confirm another PIN attempt? [y/N] y
enter PIN for Yubico YubiKey OTP+FIDO+CCID, then touch it ••••••
age: fido2-rk: wrong PIN (2 tries left); a blocked FIDO PIN can only be fixed by a reset, which destroys every credential and every file encrypted only to them
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: replug your key; it blocks PIN entry after 3 wrong attempts
```

```
$ age-plugin-fido2-rk generate --name test
…
the key needs user verification again to delete the new credential
PIN: ••••••
error: attestation failed: certificate chain does not reach a trusted root; the new credential was deleted (possible counterfeit device)
hint:  if this is a genuine key from another vendor, pass --attestation-roots FILE; to skip the check, pass --no-attestation
```

```
$ age-plugin-fido2-rk generate --name laptop
…
the key needs user verification again to delete the new credential
PIN: ••••••
error: the key returned different outputs for the same salt; the new credential was deleted (possible relay between this computer and the key)
hint:  plug the key in directly, without a hub or adapter you do not trust, and run generate again
```

## A build without runtimesecret

```
$ age-plugin-fido2-rk --version
built without runtimesecret: reduced memory hygiene; see README
age-plugin-fido2-rk v1.0.0 (age-plugin-fido2-rk-v1.0, pure Go, runtimesecret: off)
```

## The full loop

[Getting started](../guides/getting-started.md) is a transcript too: one ordered
run from `devices` through `generate`, `age`, `sops` and `recipients --expect`.
It has its own golden test against two mock keys.
