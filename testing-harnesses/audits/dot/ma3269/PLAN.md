# MA3269: Verify whether retry backoff occupies idle hedge slots

MA3265 shows why simply removing retries is not free. Independently,
the current code reserves the logical hedge slot across all transport
retries and backoff. Check whether a beneficial third range cannot
hedge while two unrelated failing ranges hold those slots but have
no active upstream request.

Use a held loopback owner, two benign failing pages, one healthy
page, and a no-contender control. Instrument the denied reservation
and active alternate GET count at that event so host jitter cannot
turn active-I/O saturation into a false backoff witness. All three
returned bodies and original fallback must be exact. If the effect
is real, price per-attempt reservation or re-pricing against the
owner after a delay. Keep transport retry correctness and the
byte budget separate from same-range sharing. No policy change
without this evidence.
