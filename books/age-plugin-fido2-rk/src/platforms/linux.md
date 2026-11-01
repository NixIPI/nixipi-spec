<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Linux

Linux is the platform this book is written for. Everything in
[Authenticator](../authenticator/index.md) and [Host security](../host/index.md)
applies as written.

<!-- provenance pending -->

**RK-platform-85871d** — On Linux the plugin may request the secret of every
credential, since every platform set includes `Linux`.

**RK-platform-ab5dcc** — x86_64 Linux is tested in CI and on hardware. aarch64
Linux is built and released as best effort, and the README says it is untested.

There is no ARM hardware to test on and no ARM CI. Declaring the system costs
nothing and lets ARM users build it; a cross-compiled static binary is released
for the same reason.

## Device access

<!-- provenance pending -->

**RK-platform-bcafb3** — The plugin relies on systemd's `60-fido-id.rules` to
grant the logged-in user access to FIDO hidraw devices (the `uaccess` tag). It
ships no udev rules and needs no NixOS module.

That is the default on NixOS and on systemd distributions, and why `fido2-token`
already works without root on the dev machine.
