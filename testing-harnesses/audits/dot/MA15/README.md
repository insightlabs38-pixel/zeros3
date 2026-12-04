# MA15: Reachability, verified accounting and dry-run collection

**EFFECTIVE for exact native resource reductions.** Reviewed full DF32 lines 27846–29962 at pin 923d85ad260e35c603cdb0a66255267dc7682605. Seven mechanisms cover scan preparation, table insertion, offline reporting and final verification. Nothing here edits engine source on the publication branch.

| Mechanism | Measured result and scope |
|---|---|
| Grow digest table only for a new digest | At exactly half load, duplicate put/add avoids a 512 KiB rehash allocation (roughly 0.20–0.23 ms to 9 ns in the isolated lane). Below-half hit unchanged; genuine growth timing inconclusive/noisy. |
| Remove shallow identity order | Direct audit of 8,192 loose files removes about 32 KiB/op; wall unchanged within noise. Deep physical ordering and verification remain in place. |
| Do not retain dry-run deletion paths | 12,000 orphan files, 15,078,204 → 14,173,500 B/op; median paired wall −6.8%, range crosses zero. Apply list and guards are unchanged. |
| Mark each validated part digest once | 32,768 refs, no observer: 6.27 → 2.38 ms, −64.6% paired, and 7.00 → 2.11 MB/op. The observed path preserves independent ownership and saves −58.5% matched wall. |
| Name only actual findings | 768 current roots plus archives: 12,164 → 10,377 allocs; wall lower at the median but not consistent. |
| Avoid healthy-read diagnostic structures | Whole-object phase on 512 native current objects plus archives: 108,968 → 76,145 B/op; wall inconclusive. |
| Assemble offline roots directly from their leased view | 1,536-current-root native stats: 8.87 → 7.32 ms and about 158 KB less per scan versus the already label-optimized control; paired median −17.6%. Small/mark-only cases have wider noise. |

The end-to-end stats/verify fixtures are warm real local stores with genuine journal roots, not destructive runs on user data or network performance claims. The part fixture seeds a valid immutable chunk list with an initialized scratch store; allocation benefits should be rechecked on production-sized upload histories. The digest benchmark isolates the table state at the growth boundary, not average application latency. No root category, verification hash, ordering, diagnostic text, pin or GC refusal rule was removed.

Reusing the exact MA1 fixed-buffer decoder diff on top of the MA15 part-ref patch reduced the 32,768-ref **observed** lane from 32,904 to 135 allocs/op and 2.90 to 1.85 MB/op, with −29.8% paired wall beyond the already optimized path. This is measured composition, not a new decoder or part of the seven-patch selected stack.

[Audit method](METHOD.md) · [reproduce](REPRODUCE.md) · [matched raw values](raw/complete-summary.tsv) · [qualification](raw/qualification.txt).
