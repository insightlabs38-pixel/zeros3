# MA328: Reuse local v1 chunk buffers only after the HTTP body closes

**Selected for large transfers.** A local v1 worker can read directly
into a recycled page; it still checks SHA-256 against the scanned digest.
Return the page only after the transport has closed every copy of its
request body, not simply when the signed server responds. This reuses
the established request tracking used by bulk, and does not change
the relay or bulk upload paths.

To avoid scratch overhead for tiny transfers, use the pool only once
planned bytes cover twice the maximum chunk size per configured worker.
The initial unconditional preview allocated more on 256 KiB; the
selected guard eliminates that first-use regression.

| Signed loopback upload bytes | Allocated bytes stock → candidate | CPU candidate / stock | A/A |
|---|---:|---:|---:|
| 256 KiB | 1,166,136 → 1,165,248 | .927 | 1.036 |
| 4 MiB | 17,604,208 → 13,681,696 | .967 | 1.041 |
| 12 MiB | 51,331,592 → 38,624,600 | .959 | 1.026 |

45 exact signed comparisons in the gated arm. Select for allocation
savings, not a repeatable latency claim. Delayed-close control returns
a response before consuming the body; the worker stays blocked until
close and the request bytes remain intact. Included size/mutation,
bulk/v1 parity, signed readback and targeted race qualification.
