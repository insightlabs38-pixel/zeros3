# MA4312: pack locality changes signed LIST CPU

On the DF110/111 owner with only MA4300's bounded scratch, four
512-key pages per arm, six alternating paired rounds, local signed
HTTP handler (process CPU, not end-to-end S3):

| Placement | Cold manifest cache | 64 entries prewarmed |
|---|---:|---:|
| Dense | 3.376 → 2.227 ms (6/6 faster) | 3.115 → 2.094 ms (5/6) |
| Interleaved | 3.534 → 2.627 ms (6/6) | 3.506 → 2.135 ms (6/6) |
| Gappy, no successful runs | 3.296 → 3.429 ms (2/6) | 3.032 → 3.407 ms (2/6) |

Separate MA4308 native instrumentation at this geometry: dense
512 → 8 reads (51,712 → 172,672 B); interleaved 512 → 96
(51,712 → 153,216 B). Not a cold-device or remote finding.
All XML, modification timestamps, cache admissions and FD release
checks matched, including small, empty and delimiter controls.
144 ordinary and 24 race cells; both pass existing cache control.
No default selection: measured penalty without pack locality and
read amplification even where process CPU improved.
