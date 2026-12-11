# MA1558: inline a single remote cache-fill run

**Qualified standalone**, DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
Apply `remote-inline-single-fill-df7172.patch` with zero fuzz.

For one contiguous owned run the caller was launching a goroutine
and waiting immediately. Execute that one run directly; leave
multiple independent workers in place. Pages still become visible
to waiters as soon as they settle; consumers verify them as before. No change to
GET sizes, retry, cache admission, signature or payload validation.

[MA1555](../MA1555/RESULT.md) measured two fewer allocations in
the 4 and 64 KiB mock single-run paths. Local mock time also fell,
but 1 MiB controls were mixed and actual WAN effects are unknown.

Six focused normal and five race cases passed. Eight concurrent
readers still share one GET (one miss, seven waits). 60 signed
reopened range responses per mode returned exact bytes, with
disk-cache restart, local offload lifecycle and raw span controls.
Both Linux architectures and the normal source seal passed.
