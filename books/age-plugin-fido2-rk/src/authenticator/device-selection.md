<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Device selection

Finding the key, with no configuration in the common case.

## The duplicate-device problem

nixpkgs builds libfido2 with PC/SC support, so libfido2's device list shows a
YubiKey with its CCID interface enabled twice: once as `/dev/hidrawN`, once as a
`pcsc://` reader. -hmac cannot tell the two apart and asks the user to set
`FIDO2_TOKEN`, whose `/dev/hidrawN` path changes on every replug. libfido2 also
probes each PC/SC reader by selecting the FIDO applet, which can deselect
OpenPGP under a running gpg or ssh session on the same YubiKey.

The plugin avoids the problem rather than solving it: it never uses libfido2 and
never touches PC/SC.

## Selection

{{#quote Q-800e7a}}

{{#quote Q-db58bf}}

<!-- provenance pending -->

**RK-ctap-6ba43f** — If `FIDO2_TOKEN` is set, the plugin uses exactly that
hidraw path and no other device.

**RK-ctap-6ed640** — Otherwise the plugin enumerates `/sys/class/hidraw/*` and
keeps each device whose HID report descriptor declares the FIDO usage page
`0xF1D0`. It takes product names and USB bus and device numbers from sysfs.

**RK-ctap-b55849** — The plugin never opens a PC/SC reader and never sends an
APDU to a smart-card interface. Each physical key therefore appears once, and a
gpg or ssh session using the key's OpenPGP or PIV application is never
disturbed.

**RK-ctap-6aba0e** — The plugin queries `authenticatorGetInfo` on each candidate
(no touch) and drops any that does not report `FIDO_2_1`, PIN/UV auth protocol
2, the `rk`, `credMgmt` and `pinUvAuthToken` options, and the `hmac-secret` and
`credProtect` extensions.

**RK-ctap-e21e1e** — With one candidate left, the plugin uses it without asking.

**RK-ctap-b4e7e5** — With several, the plugin sends `authenticatorSelection` to
all of them in parallel and shows "touch the key you want to use". The first to
answer is chosen; every other is sent `CTAPHID_CANCEL`. User verification then
happens on the chosen key only.

**RK-ctap-caa04d** — A PIN is never sent to more than one authenticator. A wrong
guess on a key the user did not mean would spend that key's retries.

**RK-ctap-3781a6** — With no candidates, the plugin fails with an error that
lists every device it found and why each was rejected.

## The `devices` command

`devices` prints the same decisions, for debugging:

```
$ age-plugin-fido2-rk devices
/dev/hidraw4   Yubico YubiKey OTP+FIDO+CCID   fw 5.8.0   rk hmac-secret hmac-secret-mc   PIN set   87 slots free   ← selected
```

{{#option O-ece768}}

{{#option O-3ddcbb}}

{{#option O-1471eb}}

<!-- provenance pending -->

**RK-ctap-514f1a** — `devices` lists every FIDO HID device found, its firmware,
its relevant capabilities, whether a PIN or built-in UV is configured, its free
resident-credential slots when it reports them, and one of: `← selected` for the
only usable key, `← usable (touch to choose)` for each of several, or the reason
it was rejected. It needs no touch and no PIN.

A key reports free slots in `authenticatorGetInfo`'s
`remainingDiscoverableCredentials`, which CTAP makes optional: spike
[`fresh-key`](../reference/spikes.md#fresh-key) found a YubiKey Bio reporting it,
and spike [`canokey`](../reference/spikes.md#canokey) found QEMU's CanoKey
leaving it out.
