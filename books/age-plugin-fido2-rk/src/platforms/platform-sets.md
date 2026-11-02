<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Platform sets

Every decryption puts the credential's long-term secret into host memory (see
the [threat model](../foundations/threat-model.md)). A host that protects it
less well should never see the secret of a credential that a better-protected
host relies on. So the platforms a credential may be used on are fixed when it
is created, and recorded where nothing can change them.

{{#quote Q-3e01a6}}

{{#quote Q-04766e}}

<!-- provenance pending -->

**RK-platform-9107eb** — A credential's platform set is fixed at creation and
stored in its `user.id` (see
[Credentials](../format/credentials.md#platform-set)). `Linux` is always a
member; every other platform is an explicit opt-in at `generate`.

`Linux` is always included because it is the best-protected host. A credential
trusted on a weaker platform loses nothing by also working on Linux.

**RK-platform-8d6c3c** — The plugin never requests the secret of a credential
whose platform set does not include the platform it is running on, whether it is
decrypting or, for a symmetric credential, encrypting.

**RK-platform-bb21d6** — The invariant holds *before* the request. The
authenticator returns a credential's secret in the same response that reveals
its `user.id`, so checking afterwards is too late.

How each platform satisfies this depends on what it lets the plugin do, and is
specified in that platform's chapter.

**RK-platform-3a7dfc** — A Linux kernel running under WSL counts as Windows. The
Linux build detects WSL (from `/proc/sys/fs/binfmt_misc/WSLInterop`, the
`WSL_DISTRO_NAME` variable, or "microsoft" in `/proc/version`) and, since v1
does not run on [Windows](windows.md), refuses there every command that talks to
a key.

A WSL 2 VM's memory is readable by the Windows host it runs on, so its trust is
Windows' trust. Other Linux VMs running on Windows hosts cannot be detected
reliably; the README says so.

**RK-platform-f13fcd** — The display name states the platform set, so a
credential appears in every credential list that shows display names, such as
ykman's and Yubico Authenticator's, with the platforms it was created for.
