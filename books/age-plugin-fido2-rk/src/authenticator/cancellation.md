<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Cancellation and robustness

## The -hmac bug

A pending request waits inside the authenticator for a touch or for user
verification. Kill the client then, without sending CTAPHID_CANCEL, and the
authenticator keeps waiting for a client that no longer exists — until its own
timeout, around 30 seconds — and rejects new requests meanwhile. In -hmac that
means waiting it out or replugging.

## Canceling a request

{{#quote Q-5b29fa}}

<!-- provenance pending -->

**RK-ctap-3992f1** — Every authenticator operation takes a cancellation context.
While a request is pending, the transport waits on both the hidraw descriptor
and an event descriptor that cancellation signals.

**RK-ctap-6ab97c** — On cancellation, the transport sends `CTAPHID_CANCEL` on
the request's channel, reads until the authenticator answers
(`CTAP2_ERR_KEEPALIVE_CANCEL` or another final status), and only then closes the
device.

**RK-ctap-d178f8** — Request, cancellation and close for one device happen on
one goroutine. No CTAP state is touched from two threads.

Owning the read loop is what makes this simple. With libfido2 the cancel would
have to be called from another thread into a blocked C call, and libfido2
documents nothing about whether that is safe.

**RK-ctap-818593** — Every wait is cancelable: touch-selection, credential
creation, assertions, credential management and fingerprint scans. During
touch-selection, every key that was not chosen is canceled the moment one is.

Spike [`ctaphid-cancel`](../reference/spikes.md#ctaphid-cancel) found the dev
key answering `CTAPHID_CANCEL` with `CTAP2_ERR_KEEPALIVE_CANCEL` within 4 ms
while it waited for a touch, and serving the next request at once.

## Signals

{{#option O-e511cd}}

<!-- provenance pending -->

**RK-ctap-76f1c7** — SIGINT, SIGTERM and SIGHUP cancel the current operation,
release the key as above, and exit with status 130. A second SIGINT within two
seconds exits at once, without waiting for the key.

In plugin mode, age and the plugin share the terminal's foreground process
group, so both receive Ctrl+C.

**RK-ctap-179069** — The plugin sets `PR_SET_PDEATHSIG` to SIGUSR1 at start, so
it releases the key even when its parent dies without signaling it (SIGKILL, a
GUI parent closing).

**RK-ctap-906e63** — On SIGUSR1, the plugin cancels as it would on SIGTERM only
if `getppid()` has changed since start; otherwise it ignores the signal. SIGINT,
SIGTERM and SIGHUP always cancel.

The parent-death signal fires when the parent *thread* that spawned the process
exits, not the parent process. Go programs such as age and sops can retire
threads, so the signal can arrive while the parent is alive and well. A signal
of its own is what lets the plugin tell that case from a real request to stop:
any other process can send SIGTERM, and the plugin must always honor it.

## Timeouts and busy keys

<!-- provenance pending -->

**RK-ctap-8a08fa** — Every wait for the authenticator has a bound,
`AGE_FIDO2_RK_TIMEOUT` (default 30 seconds). Waiting for the user to type a PIN
or answer a confirmation is not bounded. An authenticator-side user-presence
timeout is reported as "timed out waiting for touch".

**RK-ctap-ee4c4d** — On `CTAP1_ERR_CHANNEL_BUSY`, the plugin retries with
backoff for about three seconds, since another plugin process may be using the
key legitimately. Only then does it report "key is still busy with an
interrupted request; touch it once to clear it, or wait ~30s".

The second message covers the one case the plugin cannot prevent: an earlier
client killed by SIGKILL or a crash, which never got to send its cancel.
