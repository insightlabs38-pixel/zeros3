# MA2025: interleaved rolling streams did not speed index build
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Four
independent rolling fingerprints, emitted in unchanged position
order, tested at stripes 32/64/128/256. Three changed source files
each from curl, nginx and zstd, two requested sampling floors:
the actual profiles both used 2 or 3 bits in this fixture.

All 72 cases retained byte-identical table slots and exact matcher
ops across stock and candidate. Typical paired median at width128
was 1.13–1.16× stock wall time in the actual 2-bit lanes; narrower
lanes generally lost more. The nested control and larger scratch
outweighed separating the hash dependency chain. Timings cover
index construction only with recycled tables, not whole planning.

No product patch. A meaningful ablation would unroll the rolling
streams explicitly and measure actual zero-bit inputs separately.
Use LR651 archived fixture reader/helper with both included tests
on the pinned package; run TestMA2025InterleavedIndexStreamsExact.
