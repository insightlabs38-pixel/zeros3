# MA2133: signed grouped-frame scratch holdout

Four real grouped authority forms: a pin, two native delta shapes,
and a native Zstandard representation whose record fits the
1 KiB scratch. Compare stock, sketch/base sizing alone, and both
reader scratch and sizing. All 5,376 measured signed ranges
matched, hit the authoritative path, and left the retained record
unchanged after cross-request loads.

The small two-piece delta allocated about 1.5% less with both.
The pin and wider delta each moved less than 0.6%. CPU and
latency were mixed, and the representation case did not improve.
Do not make this a default signed-path patch based on the
grouped-load microbenchmark. This is independent of the
tail-only refresh fix, which removes substantially more work.
