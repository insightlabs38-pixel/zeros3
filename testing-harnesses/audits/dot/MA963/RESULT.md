# MA963: large DEFLATE entries still do not justify a new ZIP unit index

The same compact uint32 pairs and request-local sequential cursor handle independent 2–2.5 MiB DEFLATE entries from Git and libarchive release sources. Six full replays and 360 signed native ranges matched exactly, at fresh and warm cache phases.

| Fixture | Eager slices | Offset pairs | Sequential cursor |
|---|---:|---:|---:|
| Git | 187,840 B | 183,320 B | 181,984 B |
| libarchive | 146,880 B | 142,128 B | 141,024 B |

The best retained reduction (3.1–4.0%) is still small, with substantial timing variation and several raw and DEFLATE regressions. First-request allocated bytes were effectively flat on touched-DEFLATE lanes. No default or standalone change. MA960's accounting correction remains independent and does not require either representation.
