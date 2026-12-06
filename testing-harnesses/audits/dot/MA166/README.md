# MA166: Exact owned loose reads with a one-chunk bypass

**Selected as a reusable patch, not landed in the engine.** The MA165
multipart reader may reuse its stored scratch for a loose source chunk as
well. The recorded chunk length is a capacity hint, never a proof. Read
one byte past that hint: a longer file falls back to the same whole-file
read as before, a short one still reaches the same digest/length checks.
File errors retain their original path and meaning. If a single part has
zero or one chunk, don't reserve reusable scratch. There is no second
source chunk to amortize it over. Other CAS callers still use ReadFile.

The original LR103 real loose random fixture allocated 18.11→1.25 MB.
A new held fixture of eight completions per sample measured the qualified
candidate at 1,201,049→522,645 B per completion (0.846× time) for a
roughly 1.10 MB, 18-chunk loose object. The 45.9 KB two-chunk loose
fixture measured 123,428→83,991 B (0.937×). A 13-byte packed control
avoided the scratch path and allocated 7,399 B instead of 12,377 B in
this sample; very small results were noisy and no wall-time claim is made
for them. Packed control sees no new loose treatment.

A signed replay fixture recovered 84 packed and 74 loose source refs,
then completed and fetched byte-exact content, ETag and canonical chunk
list relative to an ordinary PUT. Missing loose input left the upload
intact and published no object. MA165 packed ownership checks were rerun.
No new format, cache, or verification shortcut.
