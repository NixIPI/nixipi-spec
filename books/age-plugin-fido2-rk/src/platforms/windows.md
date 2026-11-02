<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Windows

**Deferred until after v1**, because Windows needs keys separate from Linux's.
Nothing in v1 runs on Windows; this chapter records what is reserved, and what
the research before the deferral found, so that adding it reshapes nothing.

{{#quote Q-1ec7a1}}

<!-- provenance pending -->

**RK-platform-9bdca2** — Flag bit 2 and the platform-set member `Windows` are
reserved for Windows. v1 never sets them and treats a credential that has bit 2
set as foreign.

v1's `generate` has no `--windows`, and a Linux kernel running under WSL counts
as Windows (see [Platform sets](platform-sets.md)).

## Why it needs separate keys

{{#option O-8bc8ce}}

{{#option O-6f813b}}

{{#quote Q-87043c}}

Since Windows 10 1903, programs without administrator rights cannot talk to FIDO
devices over raw HID. They must use the operating system's WebAuthn API,
`webauthn.dll`, which owns the dialog: PIN entry, fingerprint scans and choosing
a key happen in Windows' own interface, and its prompts never say which
credential a request wants. Another program's request for this RP looks the same
as the plugin's, and given an empty allow list, one PIN and touch return the
output of every PIN-protected credential of this RP on the key. Spike
[`windows-picker`](../reference/spikes.md#windows-picker) found the account
picker naming credentials by user name only, and appearing only after the PIN
and the touch, once the key had answered for every credential. Platform sets
cannot keep a Linux-only credential from such a request, so a key that decrypts
on Windows must hold Windows credentials only.

This is touch confusion, as on any host (see the [threat
model](../foundations/threat-model.md#out-of-scope)), and one PIN and touch
returning every credential is CTAP's own behavior, which the plugin relies on
when it decrypts on Linux (spike
[`multi-hmac`](../reference/spikes.md#multi-hmac)). What Windows changes is the
plugin's own use: decrypting there means approving prompts for this RP as a
matter of course. A key without Windows credentials is not in that position.
Used on Windows for another relying party, such as a website's sign-in, its
requests reach only that relying party's credentials, and Windows' prompt names
the relying party.

## The expected shape

{{#quote Q-3e01a6}}

{{#quote Q-23b6db}}

{{#option O-79ee7e}}

{{#option O-cde0bb}}

{{#option O-c5f653}}

Recorded so the reservation can be judged:

- **Credentials**: created on Linux with `generate --windows`, platform set
  `Windows+Linux`, on a key that holds no other credential of this plugin, which
  `generate` would enforce. A Windows credential could also be
  [symmetric](../format/symmetric.md), so that a Windows compromise would expose
  only the files actually decrypted there.
- **No touch-only credentials**: Windows verifies the user for every request
  that asks for `hmac-secret`, even with verification discouraged, so it only
  ever obtains a credential's with-UV secret (spike
  [`windows-no-uv`](../reference/spikes.md#windows-no-uv)). `generate` would
  refuse `--windows --no-uv`. Windows also asks for the PIN on every such request.
- **Raw salts**: an unprivileged program passes its own `hmac-secret` salts
  through unchanged with `WEBAUTHN_AUTHENTICATOR_HMAC_SECRET_VALUES_FLAG`
  (`0x00100000`), rather than hashed as WebAuthn's PRF extension hashes them
  (spike [`windows-raw-salt`](../reference/spikes.md#windows-raw-salt)).
- **The invariant**: Windows offers no way to look at a credential before its
  secret is returned, so the plugin would never make an empty-allow-list
  request there. It would decrypt only with a [pinned identity](../format/identities.md)
  whose flags include the `Windows` bit, refuse any other before a request, and
  wipe and report an output whose returned `user.id` lacks `Windows`.
- **Decrypt-only**: there is no credential management for external keys, so
  `generate`, `list`, `delete`, `recipients`, `pinned-identities` and `devices`
  would stay Linux-only.
- **Host security**: none of the Linux [measures](../host/index.md) exist
  there: no `memfd_secret`, no Landlock, no non-dumpable mode, no
  `runtime/secret`. The secret also passes through Windows' WebAuthn service,
  outside the plugin's process, and the pagefile, hibernation and Windows Error
  Reporting crash dumps can all capture it.
- **The event log**: `Microsoft-Windows-WebAuthN/Operational`, on by default as
  a 5 MB ring that any signed-in user can read, records each request in the
  clear: the RP ID, a credential's user name, display name and ID, and the
  calling program's path. It keeps the PIN, salts and outputs only encrypted or
  redacted (spikes [`windows-no-uv`](../reference/spikes.md#windows-no-uv) and
  [`windows-picker`](../reference/spikes.md#windows-picker)).
- **Backend**: pure Go, calling `webauthn.dll` through
  `golang.org/x/sys/windows`, with `WebAuthNCancelCurrentOperation` for
  cancellation. `go-ctap/winhello` is a reference for the API.
- **Label budget**: unchanged. The 25-byte budget was computed from the longest
  suffix any platform set can produce, `Win+Linux` included.
