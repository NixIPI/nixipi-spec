<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Transcripts

The text of each interaction. These are the targets of the golden tests (see
[Testing](../engineering/testing.md)), run against the mock authenticator.

<!-- provenance pending -->

**RK-cli-e25e74** — Each transcript below is normative for its lines, their
order, and their wording, except: device names, paths, counts, dates, versions,
labels, recipients and fingerprints vary with the run; the `age: fido2-rk:`
prefix is age's own and is normalized; and long recipients are shortened here
with `…`.

**RK-cli-288114** — Every transcript in this chapter has a golden test, and the
golden tests cover nothing this chapter does not show.

## generate on a YubiKey 5

```
$ age-plugin-fido2-rk generate --name laptop
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "laptop - Age - Linux - PQ"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico YubiKey 5 Series (fw 5.8.0) ✓
✓ created "laptop" (86 slots left)

age1fido2-rk1qvqs…3xk9w2
fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1

decrypt with:   age -d -j fido2-rk FILE
sops key line:  export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
backup:         this key is the only copy of this credential. Add a second key
                (age-plugin-fido2-rk generate on another YubiKey) or an offline
                age1pq1… recipient, and encrypt to both.
```

## generate without --name

```
$ age-plugin-fido2-rk generate
label (optional, up to 25 bytes):
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "Age - Linux - PQ"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico YubiKey 5 Series (fw 5.8.0) ✓
✓ created credential 7c2e90… (85 slots left)
…
```

A credential without a label is named by a credential-ID prefix.

## generate on a YubiKey Bio

```
$ age-plugin-fido2-rk generate --name travel
using Yubico YubiKey Bio Series - FIDO Edition (/dev/hidraw5)
display name: "travel - Age - Linux - PQ"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
scan your fingerprint…
attestation: Yubico YubiKey Bio Series (fw 5.7.4) ✓
✓ created "travel" (24 slots left)

age1fido2-rk1qvqs…m7d0q4
fp: 4be2 90d7 1a6c f3e8 0d55 b2c9 7e14 a083
…
```

No "PIN", and no "touch your key" after the scan.

## generate --no-uv

```
$ age-plugin-fido2-rk generate --name ci-touch --no-uv --classic
warning: --no-uv means anyone holding this key can decrypt with a touch alone
         <the finding of spike silent-hmac goes here>
continue? [y/N] y
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "ci-touch - Age - Linux - X25519 - no-UV"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
[1/2] touch your key to create the credential…
[2/2] touch your key to derive the touch-only key…
attestation: Yubico YubiKey 5 Series (fw 5.8.0) ✓
✓ created "ci-touch" (84 slots left)

age1fido2-rk1qyqs…c8hh0r
fp: 2e8f a4c3 6d09 b71e 58fa 0c3d e692 47a1
```

The PIN is asked for even here, because creating a resident credential requires
it. The second touch derives the touch-only secret (see [Generating a
credential](../authenticator/generate.md#obtaining-the-secret)).

## generate --windows

```
$ age-plugin-fido2-rk generate --name travel --windows
warning: this credential's secret will be exposed to Windows, which lacks this
         plugin's memory protections. Encrypt to it only what you need on
         Windows. Any Windows program can ask your key for any credential given
         your touch and PIN: if a Windows prompt ever names a credential with
         "Age - Linux", refuse it. For full isolation, use a separate key.
continue? [y/N] y
…
✓ created "travel" (83 slots left)

age1fido2-rk1qvqs…p0d3ks
fp: c7d1 52aa 0f9e 3b46 d8e0 61c2 9a7f 15bd
pinned identity (use this on Windows):
AGE-PLUGIN-FIDO2-RK-1…
```

## generate --symmetric

```
$ age-plugin-fido2-rk generate --name vault --symmetric
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "vault - Age - Linux - Sym"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico YubiKey 5 Series (fw 5.8.0) ✓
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
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: touch your key…
```

```
$ age -r age1fido2-rk1qyp…k3m8sa -o vault.age notes.txt
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
age: error: credential "vault" is not on Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
hint:  plug in the key that holds "vault"
```

Decrypting a file encrypted to a symmetric recipient looks exactly like
decrypting any other.

## Decrypting on a YubiKey 5

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: touch your key…
my secret notes
```

## Decrypting on a Bio, with a missed finger

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: using Yubico YubiKey Bio Series - FIDO Edition (/dev/hidraw5)
age: fido2-rk: scan your fingerprint…
age: fido2-rk: fingerprint not recognized (2 tries left)
age: fido2-rk: scan your fingerprint…
my secret notes
```

## Decrypting with two keys plugged in

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: 2 keys found; touch the key you want to use…
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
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
laptop     2026-10-18  2d     yes  PQ      Linux           yes       9f3a1c…
travel     2026-10-18  2d     yes  PQ      Windows+Linux   yes       2b77e0…
ci-touch   2025-03-02  1y 7m  no   X25519  Linux           yes       41be07…
-          2026-10-20  0d     yes  PQ      Linux           yes       7c2e90…
83 of 100 slots free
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
travel   no match in ~/infra/.sops.yaml
  fp: c7d1 52aa 0f9e 3b46 d8e0 61c2 9a7f 15bd
  age1fido2-rk1qvqs…p0d3ks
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
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: touch your key…
```

## Errors

On a Yubico key, hints name `ykman`; on other keys they name `fido2-token` or
describe the action (see [Messages and errors](messages.md)).

```
$ age-plugin-fido2-rk generate
error: Yubico YubiKey OTP+FIDO+CCID has no PIN set and no fingerprint enrolled
hint:  set a PIN with `ykman fido access change-pin`, or pass --no-uv (not recommended)
```

```
$ age-plugin-fido2-rk generate
error: no free resident-credential slots on Yubico YubiKey OTP+FIDO+CCID (0 of 100)
hint:  age-plugin-fido2-rk list / delete, or ykman fido credentials list
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: key is still busy with an interrupted request; touch it once to clear it, or wait ~30s
```

```
$ age -d -j fido2-rk ci.age
age: fido2-rk: credential "ci-touch" was created without UV but the key now forces UV (alwaysUv); it can't be decrypted on this key in this mode
hint:  turn off alwaysUv with `ykman fido config toggle-always-uv`
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: 3 PIN tries left before the key's PIN locks for good
confirm another PIN attempt? [y/N] y
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: wrong PIN (2 tries left). A blocked FIDO PIN can only be fixed by a reset, which destroys every credential and every file encrypted only to them
```

```
$ age -d -j fido2-rk notes.age
age: fido2-rk: replug your key; it blocks PIN entry after 3 wrong attempts
```

```
$ age-plugin-fido2-rk generate --name test
…
error: attestation failed: certificate chain does not reach a trusted root; the new credential was deleted (possible counterfeit device)
hint:  if this is a genuine key from another vendor, pass --attestation-roots FILE; to skip the check, pass --no-attestation
```

## Windows refusals

```
C:\> age -d -j fido2-rk notes.age
age: fido2-rk: on Windows, only a pinned identity of a Windows credential can be used
hint:  on Linux, run `age-plugin-fido2-rk pinned-identities` and use the Windows+Linux one here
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
