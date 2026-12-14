# MA3230: Freeze the detached roster's canonical timestamps

Use 16-byte offset rows plus a shared ISO-date arena in place of
40-byte offset+time rows. A normal timestamp costs 24 bytes, so
logical retained charges stayed exactly 484,765 B curl and
199,029 B libarchive. The wide-date fallback charges its actual
rendered length. 200 exact flat page projections per normal and race
lane, including Unicode and same-key marker controls.

Warm typed projection medians:
- 32 fields: ~2.53–2.65 → 1.02–1.03 µs, 33 → 1 allocations.
- 1,000 fields: ~80–82 → 27–34 µs, 1,001 → 1 allocations.
- Cold conversion: ~0.30 ms for curl and 0.22 ms libarchive,
  roughly 145–183 repeated 32-row pages to recover, or 5–6
  1,000-row pages, at these separate method medians.

Not a signed speedup claim. In particular, the prior direct emitter
already avoids intermediate date strings; these gains cannot
be added to the MA3233 port. MA3234 measures the proper warmed
direct-vs-direct comparison before proposing a cache variant.
