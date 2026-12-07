# MA304: Fixed-width output scratch for ListObjectsV2 XML

**Selected on the audit overlay.** This is post-validation output rendering:
namespace pagination, token generation, metadata acquisition, integrity checks,
encoding-type=url key transformation, and failure before HTTP 200 are unchanged.
The standard XML text escaper is reused; fixed schema tags bypass reflection.

| Page cells | Candidate time / stock | A/A | Allocated bytes stock → candidate |
|---|---:|---:|---:|
| Empty, normal | .670 | 1.014 | 4,692 → 5,200 |
| 128 objects, short keys | .323 | 1.002 | 5,592 → 5,218 |
| 1,000 objects, short keys | .307 | .966 | 10,246 → 5,222 |
| 1,000 objects, long URL-form keys | .862 | 1.000 | 10,246 → 5,222 |
| 1,000 rows, 75% common prefixes | .287 | .986 | 6,246 → 5,222 |

This is component timing, seven matched rotations with native wire bytes checked,
not whole request time. The first preview regressed long URL-form keys to 1.29 MB
heap at 1,000 rows. The final encoder escapes longer strings in bounded slices
and never cuts a valid UTF-8 sequence. The empty case trades 508 bytes for lower
component latency; the wide pages above save memory.

1,100 generated shape/field cases and 182 explicit cut-boundary cases are
byte-identical across both encoders (status and media type also checked in the
shape suite). Existing native signed listing tests cover URL encoding, Unicode,
XML escape, optional fields, invalid token and exact delimiter pagination.
