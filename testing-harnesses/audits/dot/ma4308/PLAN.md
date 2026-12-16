# MA4308: bounded-gap verified pack-reader trial for LIST manifests

MA4302 found no strictly adjacent manifests, but a modest absolute
gap price in dense/interleaved placements. Test actual native read
calls/bytes over the same signed pages: lexical single reads,
physically sorted single control, and physically sorted windows
that merge only 256/512-byte gaps. 64-record and 256 KiB span caps,
same pack and snapshot, monotonic non-overlapping offsets, independent
record header/digest validation exactly as before. Existing read callers
continue to require strict adjacency.

Decode time-only manifests before the run buffer is reused, preserving
original identity, and compare against stock signed output/source
timestamps. Treat this as an isolated native read experiment, not
integration into LIST, no new cache or delayed error path yet.
Measure calls, actual byte input, CPU, peak reader buffer and normalized
warm/cold controls. Avoid a default if faster syscall batches overread
too much or lose under diverse placements.
