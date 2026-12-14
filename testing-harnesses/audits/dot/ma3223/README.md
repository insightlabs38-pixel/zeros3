# MA3223: Do not retain whole retired uploads in a roster cache

Three interleaved native repetitions made 16 typed multipart
uploads with 4,096 distinct typed parts each, then removed the
authoritative map entries while preserving the hypothetical
cache. Some test keys share a name, while every upload ID differs.
This is an isolated Go heap experiment, not a disk allocation or
production RSS estimate.

| Retained view | Median live Go heap after map removal | Reachable part slots |
| --- | ---: | ---: |
| None | 0.47 MB | 0 |
| Whole upload pointers | 18.04 MB | 65,536 |
| Identity-only header | 0.47 MB | 0 |

A header costs 56 bytes vs an 8-byte pointer before keys. The
detached view matched the actual XML-facing identity fields,
including Unicode, duplicate keys and initiation time, in normal
and race; the full heap comparison ran in normal mode only.
An immutable copied arena is tested separately in MA3224 and
its capture-lock alternative in MA3227. Do not ship the faster
pointer-cache prototype on method timings alone.
