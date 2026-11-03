<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Memory

Where secrets live while the plugin runs, and how they stop existing.

The secrets are: the PIN, the PIN-protocol shared secret and token, the hmac
outputs, the derived seeds and scalars, and the file key while the plugin holds
it.

## Secret buffers

{{#quote Q-6da8d6}}

<!-- provenance pending -->

**RK-host-d63a6f** — Secret byte buffers are allocated outside the Go heap, in a
`memfd_secret(2)` mapping. Where `memfd_secret` is unavailable, they fall back
to an anonymous mapping that is `mlock`ed and marked `MADV_DONTDUMP` and
`MADV_WIPEONFORK`.

`memfd_secret` pages are removed from the kernel's direct map, never swapped,
and block hibernation while they exist. The system call has been enabled by
default since Linux 6.5; the dev machine runs 7.2. The buffers occupy a few
pages, well inside the default 8 MiB `RLIMIT_MEMLOCK`.

Spike [`memfd-secret`](../reference/spikes.md#memfd-secret) found the system
call working on the dev kernel without boot parameters.

**RK-host-cd2389** — Every secret buffer is zeroed with a write the compiler may
not elide, then unmapped, as soon as it is no longer needed.

**RK-host-6d1fca** — The CTAP client builds every PIN-protocol plaintext (the
PIN hash, the hmac salt encryption input) in a secret buffer, and decrypts every
PIN-protocol response (the token, the hmac output) into one.

## Go-heap copies

Some copies cannot be kept off the Go heap: the bech32 seed string age's parser
requires, the internals of HKDF, of age's X25519 and ML-KEM code and of
`crypto/hpke`, the plugin framework's handling of the file key, and the PIN
string the framework returns from a prompt.

<!-- provenance pending -->

**RK-host-567037** — Code that can copy a secret onto the Go heap runs inside
`secret.Do` from Go 1.26's `runtime/secret`, built with
`GOEXPERIMENT=runtimesecret`. After the decrypt phase, the plugin calls
`runtime.GC()` so that unreachable allocations are erased promptly.

`secret.Do` erases registers and stack when the function returns, and erases
heap allocations made inside it once the garbage collector finds them
unreachable.

Spike [`runtime-secret`](../reference/spikes.md#runtime-secret) found a secret
allocated inside `secret.Do` erased by the next garbage collection, and one
allocated outside it not. The package protects linux/amd64 and linux/arm64
only, and not goroutines started inside `secret.Do`: code that handles secrets
starts none.

**RK-host-531266** — A binary built without `GOEXPERIMENT=runtimesecret` prints,
on every run, one line to standard error — "built without runtimesecret: reduced
memory hygiene; see README" — and `--version` shows the same.

The plugin detects this at build time with a `//go:build
goexperiment.runtimesecret` file. The point is a `go install` user who forgot
the environment variable: their build works, but it must not pretend to be
equivalent.

**What remains**: buffers allocated *before* `secret.Do` is entered, notably the
plugin framework's standard-input buffer, which briefly holds the PIN line in
base64. Fixing that needs age's plugin framework to hand over the PIN and accept
a seed as byte slices; the project requests both upstream.

## Lifetimes

<!-- provenance pending -->

**RK-host-7de2af** — The PIN exists from the prompt until the token has been
obtained. Each credential's hmac output exists from the assertion response until
its key has been tried against the stanzas; it is then wiped before the next
credential's is used. Nothing secret survives one invocation.

## Whole-process locking

<!-- provenance pending -->

**RK-host-696538** — `mlockall` is used only when `AGE_FIDO2_RK_MLOCKALL=1` is
set, and only when `RLIMIT_MEMLOCK` allows it. It is never the default.

The limit on the dev machine is systemd 261's built-in `DefaultLimitMEMLOCK` of
8 MiB, matching the kernel default since 5.16, and it is the hard limit too. The
limit counts mappings, not resident pages, and a Go program maps far more than
it touches: spike [`mlockall`](../reference/spikes.md#mlockall) found one with
2.5 MB resident already mapping 1.2 GB, so `mlockall` fails with `ENOMEM` under
the 8 MiB limit even with `MCL_CURRENT` alone, at start. The plugin itself,
decrypting on the dev key, peaked at 6.9 MB resident while mapping 1.26 GB. `AGE_FIDO2_RK_MLOCKALL`
therefore takes effect only where the limit has been raised far beyond the
default. The secret buffers above already keep the important material out of
swap.

## On the wire

The `hmac-secret` salt and output travel encrypted under the PIN-protocol shared
secret, and the PIN travels as an encrypted hash. Nothing secret crosses USB in
the clear. The shared secret comes from a P-256 key agreement, so a recording of
that traffic is exposed to a future quantum computer, which the [threat
model](../foundations/threat-model.md#out-of-scope) puts out of scope.
