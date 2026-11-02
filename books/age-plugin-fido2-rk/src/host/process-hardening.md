<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Process hardening

## No core dumps, no inspection

<!-- provenance pending -->

**RK-host-90a957** — At start, before anything secret exists, the plugin sets
`PR_SET_DUMPABLE` to 0 and `RLIMIT_CORE` to 0.

A non-dumpable process produces no core dump, which matters on machines whose
`core_pattern` hands crashes to systemd-coredump and stores them on disk — the
dev machine is one. It also refuses `ptrace` attachment and `/proc/<pid>/mem`
reads by other processes of the same user. Root can still do both.

## The sandbox

<!-- provenance pending -->

**RK-host-09bf58** — Immediately after parsing its arguments — with the `-o`
file, if any, already open — the plugin applies a Landlock ruleset that leaves
the whole filesystem readable and makes nothing writable or creatable except
read-write access to `/dev/hidraw*`, `/dev/tty` and `/dev/null`.

**RK-host-997562** — Where the kernel's Landlock ABI is 4 or later, the ruleset
also denies all TCP bind and connect. The plugin needs no network, so this only
limits what a compromised dependency could do.

**RK-host-d59dfd** — The ruleset is applied to every thread of the process: with
`LANDLOCK_RESTRICT_SELF_TSYNC` where the kernel provides it, otherwise with Go's
`syscall.AllThreadsSyscall`.

`AllThreadsSyscall` is available only because the plugin does not use cgo.

**RK-host-f030ea** — On a kernel without Landlock, the plugin continues
unsandboxed and says so in its debug output.

Spike [`landlock`](../reference/spikes.md#landlock) found the dev kernel at
Landlock ABI 10, with `LANDLOCK_RESTRICT_SELF_TSYNC` restricting every thread.
hidraw I/O works inside it: the dev key's node, opened after the ruleset was
applied, answered CTAPHID INIT and getInfo. Where the ruleset also
handles device ioctls (ABI 5 and later), its rules for `/dev/hidraw*` and
`/dev/tty` allow them: the PIN prompt turns off echo with one.

## Test-only code

{{#option O-55e33b}}

<!-- provenance pending -->

**RK-host-471981** — Support for the [test
seam](../engineering/conformance.md#the-test-seam), `AGE_FIDO2_RK_MOCK`, exists
only in test builds. A release build ignores the variable, and the conformance
suite checks that it does.

Otherwise an environment variable could redirect `generate` to a mock whose
secrets an attacker controls.
