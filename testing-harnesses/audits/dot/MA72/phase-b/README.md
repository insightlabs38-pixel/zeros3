# MA72 phase B: construction and independent verification

The selected composition now skips redundant reads of already-read SST block
payloads after the original block checks and avoids hashing nested tar members
against an empty sharing set. SST input reached 54,803 B/156 calls versus
103,154 B/230 calls; tar reached 6,657,196 B/313 calls versus 9,564,052 B/412.
The archive and splice representation IDs remain exact. Native lz4/SST
build scratch reuse also cuts allocated bytes, independently of source I/O.

Selected no-wire-change patch passes B10 exact, optimize/reopen, refusal,
damage, child sharing, concurrent reads, window-cache and SST range controls,
standalone build/vet and a targeted 1,560-read window-cache race comparison.
The longer native process-kill matrix is still running. The less useful
cropped PAGE output and cross-window read reuse are preserved as ablations.
