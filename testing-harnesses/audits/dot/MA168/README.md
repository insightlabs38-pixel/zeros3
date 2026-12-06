# MA168: Native compact multipart recipes without crossing a durability group

**Qualified preview only. No new default or selected engine source.**
Keep the ordinary fields in the original JSON header and independently
encode inline chunk refs inside this one existing part frame. Dense binary
uses full SHA-256 bytes plus the length. The exact smaller-of-two gate
uses a per-record dictionary only when it is actually smaller. Two small
seen-bit checks avoid allocating the table for most distinct inputs, but
cannot hide a true repeated digest pair. Already-paged recipes remain
unchanged. Neither frames nor cross-record durability boundaries change.

| 80 durable native J2 updates | JSON journal blocks | Compact preview |
|---|---:|---:|
| Random | 1,626,112 B | 626,688 B |
| Repeated | 1,290,240 B | 53,248 B |
| Periodic | 425,984 B | 36,864 B |

These are actual allocated journal deltas, excluding the one-time format
metadata edit and body records. Current pages were independently measured
in LR104 and can still win on frequently reused recipes across records.
Steady-state 48-write ratios with the screen were 0.409× random, 0.297×
repeated and 0.465× periodic. Random allocated about 471 KB per sample
instead of 1.14 MB; exhaustive dictionary consideration on random
allocated ~1.96 MB and took 0.744×. The first two-serialization prototype
was notably slower and isn't the preferred preview.

The scratch opt-in writes a distinct J2 format fence before its first
compact record. Legacy JSON remains the default even after an open reads
a fenced store. The previous executable refused the marker; the new one
restored and completed a signed upload containing all three JSON, compact
and paged forms. No consumer may infer length equality from the encoding
alone. Journal CRC/digest and native ref validation still apply.
