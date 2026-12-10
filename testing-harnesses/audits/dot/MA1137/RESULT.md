# MA1137: qualify scoped root price, live-incarnation FIFO and sparse offsets together

**Disposition:** qualified as one alternative patch against closed DF67/68 `12935983542a73d42cc53c696f36db25150b46e1`; do not stack it on MA1132, MA1136 or MA1138. No production integration. The standalone diff reconstructs the tested source at zero fuzz.

- The approved root accountant recognizes the new sparse layout but charges the dense-equivalent offset allocation plus the actual descriptor header. The qualifying 128-ref root increases from 8,804 to 8,828 charged bytes (+24 bytes); this is not a lowering of the bound. The first run correctly failed a stale expected-charge assertion; the retry changed only test expectations, not the production formula.
- Real persisted same-UUID replacement: 8 exact signed reads, four roots retained at 37,104 bytes under the 37,200-byte diagnostic cap, newest incarnation retained, oldest other live entry evicted, zero fallbacks.
- Packed reads: 144 exact signed ranges, zero fallback, deep Verify. Retained offset arrays at 48/128/640 refs: 392/32/160 bytes. Separate >4 GiB logical offset check passed. Array bytes are not whole-store memory or RSS.
- Focused and race receipts repeat the checks plus strict producer identity. No object/format change. Like MA1136, this variant regenerates the C/O/P producer fingerprints. A prior disposable plan-cache graph gave 18 option misses and 8 shortlist hits on first run; the next run hit all 18 options and matched the cache-disabled graph. No estimate for real upgrade warm-up or throughput.
