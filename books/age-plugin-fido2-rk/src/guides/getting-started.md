<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Getting started

The whole loop on a fresh NixOS machine: an everyday YubiKey 5 and a backup key,
age, sops, and recovering recipients with nothing on disk. Long post-quantum
recipients are shortened with `…`.

This walkthrough is also a golden test (see
[Testing](../engineering/testing.md)), so it cannot drift from what the plugin
does.

## 1. Install

Add the flake to the inputs of your system or home-manager configuration:

```nix
inputs.age-plugin-fido2-rk.url = "gitlab:nixipi/age-plugin-fido2-rk";
inputs.age-plugin-fido2-rk.inputs.nixpkgs.follows = "nixpkgs";
```

Then install it next to age and sops:

```nix
environment.systemPackages = [
  pkgs.age
  pkgs.sops
  inputs.age-plugin-fido2-rk.packages.${pkgs.system}.default
];
```

```
$ age-plugin-fido2-rk --version
age-plugin-fido2-rk v1.0.0 (age-plugin-fido2-rk-v1.0, pure Go, runtimesecret: on)
```

Without Nix, download a release binary and verify it first; see
[Installation](../integrations/installation.md#release-binaries).

## 2. Check the key

```
$ age-plugin-fido2-rk devices
/dev/hidraw4   Yubico YubiKey OTP+FIDO+CCID   fw 5.8.0   rk hmac-secret hmac-secret-mc   PIN set   87 slots free   ← selected
```

One entry, even with pcscd and gpg running: the plugin never touches the key's
smart-card interface.

## 3. Create the everyday credential

```
$ age-plugin-fido2-rk generate --name laptop -o laptop.pub
using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
display name: "laptop - Age - Linux - PQ"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico YubiKey 5 Series (fw 5.8.0) ✓
✓ created "laptop" (86 slots left)

age1fido2-rk1qvqs…3xk9w2
fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1
wrote public recipient to laptop.pub

decrypt with:   age -d -j fido2-rk FILE
sops key line:  export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
backup:         this key is the only copy of this credential. Add a second key
                (age-plugin-fido2-rk generate on another YubiKey) or an offline
                age1pq1… recipient, and encrypt to both.
```

`laptop.pub` holds a public recipient, and exists only because `-o` asked for
it.

## 4. Create the backup credential

Swap in the second key:

```
$ age-plugin-fido2-rk generate --name backup -o backup.pub
using Yubico YubiKey 5C NFC (/dev/hidraw5)
display name: "backup - Age - Linux - PQ"
              (changeable with --display-name or ykman; keeping the details after the label is recommended)
PIN: ••••••
touch your key…
attestation: Yubico YubiKey 5 Series (fw 5.7.4) ✓
✓ created "backup" (99 slots left)

age1fido2-rk1qvqs…m7d0q4
fp: 4be2 90d7 1a6c f3e8 0d55 b2c9 7e14 a083
wrote public recipient to backup.pub
```

## 5. age

Encrypting needs no key and shows no prompt:

```
$ cat laptop.pub backup.pub > recipients.txt
$ age -R recipients.txt -o notes.age notes.txt
```

Nothing local is needed to decrypt:

```
$ rm laptop.pub backup.pub
$ age -d -j fido2-rk notes.age
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: touch your key…
my secret notes
```

Mixing a post-quantum recipient with a classic one is refused, and Ctrl+C at the
touch prompt releases the key at once:

```
$ age -R recipients.txt -r age1qz5…classic -o x.age x.txt
age: error: incompatible recipients: can't mix post-quantum and classic recipients

$ age -d -j fido2-rk notes.age
age: fido2-rk: touch your key…
^C
age: fido2-rk: canceled; key released
```

## 6. sops

In `~/infra/.sops.yaml`:

```yaml
creation_rules:
  - path_regex: secrets/.*\.yaml$
    age: >-
      age1fido2-rk1qvqs…3xk9w2,
      age1fido2-rk1qvqs…m7d0q4,
      age1…hostkey-from-ssh-to-age
```

The everyday key comes first. The host key is classic, so these files are only
as strong as that classic key; see [sops-nix](../integrations/sops-nix.md).

The identity is a constant and not secret, so it can live in a shell profile.
Encrypting needs no key:

```
$ export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
$ cd ~/infra
$ sops encrypt -i secrets/db.yaml
```

Editing prompts once; on save, sops re-encrypts to all three recipients without
the key:

```
$ sops edit secrets/db.yaml
age: fido2-rk: using Yubico YubiKey OTP+FIDO+CCID (/dev/hidraw4)
Enter PIN for Yubico YubiKey OTP+FIDO+CCID: ••••••
age: fido2-rk: touch your key…
```

```
$ sops decrypt secrets/db.yaml | grep password
password: hunter2
```

`sops decrypt` prompts the same way before printing. With only the backup key
plugged in, sops tries the everyday key's blob first, so there is one wasted
prompt before the right one.

## 7. Recover the recipients

Nothing local is left. From anywhere inside the repository:

```
$ cd ~/infra/secrets
$ age-plugin-fido2-rk recipients --expect
reading expected recipients from ~/infra/.sops.yaml
PIN: ••••••
touch your key…
laptop   ✓ matches attested recipient (from ~/infra/.sops.yaml)
  fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1
  age1fido2-rk1qvqs…3xk9w2
```

Every recipient comes back from the key alone, and `--expect` confirms it is the
one attested at `generate`. Mismatches are reported for what they are:

```
travel   no match in ~/infra/.sops.yaml
ci-touch matches, but generated with --no-attestation
laptop   tampered: same credential, altered flags
```

To keep a copy, ask for one: `age-plugin-fido2-rk recipients -o recipients.txt`.

Throughout, the plugin wrote nothing that `-o` did not ask for, and nothing it
wrote was secret.
