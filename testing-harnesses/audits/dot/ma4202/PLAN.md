# MA4202: align external Parquet footer frames to suffix demand

MA4188 forced genuinely external pieces, so a 16KiB suffix can touch
less footer content without inlining the complete body. Keep the 8-byte
trailer inline and compare start-aligned vs end-aligned authenticated
body frames: bounded suffix should no longer straddle two arbitrary body
frames. Factor widths 8/16KiB, isolate 4/8/16/32/64KiB exact signed
suffixes, plus typed data page and entire metadata/whole object. Physical
metadata and authenticated root costs still count. Existing frame wire
grammar only; no assumed default look-ahead or universal speed/current
cache benefit.
