# MA1532: pass verified root digests directly to offload planning

After MA1529's binary pack-usage change, the planner still wraps
verified manifest digests in temporary hex strings for its observer,
then immediately decodes them. The experiment borrows the original
verified digest bytes instead. Multipart and derived chunk refs use
the unchanged fallback. Root enumeration order and all validation
remain unchanged. This is experimental source and paired receipts,
not the final patch.

Four alternating pairs in each of two real-store fixtures and two
planning configurations. All 32 exact grouped plans, usage arrays,
protected metadata counts and report fields matched. The history
fixture includes active multipart, current/history roots and a real
snapshot, while the release fixture has actual unpacked curl source
members and its original tarball. Compare to the already binary
pack-usage control, not to stock:

| Fixture | Configuration | Median allocated bytes control → borrowed | Paired wall ratio |
|---|---|---:|---:|
| Curl file objects + archive | single | 1,709,248 → 1,577,632 | 0.89 |
| Same | bundle policy | 1,709,248 → 1,577,624 | 0.94 |
| History + snapshot + active multipart | single | 629,160 → 459,672 | 0.75 |
| Same | bundle and byte cap | 634,384 → 464,552 | 0.73 |

The savings are planning allocation only. The fixture changed
between MA1529 and MA1532, so do not multiply the percentages to
claim total savings. A clean implementation and root-by-root proof
are separate from the two prototypes.
