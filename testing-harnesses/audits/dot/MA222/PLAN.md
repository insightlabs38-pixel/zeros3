# MA222: Price a verified manifest's original timestamp spelling

LR145's stable charge is promising only if production can observe the
original field width cheaply. Decode of a parsed time can canonicalize
trailing zeros and a numeric UTC offset, so do not reconstruct original
length from a time.Time. A zero-copy ZMF2 field slice looks possible
during normal binary validation; a separate JSON scan can save
allocations but still traverse every chunk reference.

Compare ordinary envelope shapes and then the actual checked-in JSON/
ZMF2 encoders, using standard Go validation and verified successful
timestamp/barrier semantics. Measure ordinary existing JSON decode,
a timestamp-only JSON pass with RawMessage, and a read-only binary
prefix observation. The last operation is a lab view after verified
bytes and cannot be used as a standalone parser, authority grant or
reason to omit complete validation. Preserve a proof/checkpoint, not
a speculative live storage patch.
