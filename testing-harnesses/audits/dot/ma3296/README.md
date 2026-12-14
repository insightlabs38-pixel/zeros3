# MA3296: Do not format, copy and decode valid parts twice

The ordinary merge eagerly formats a diagnostic and copies accepted
chunk references even with no observer. It then decodes their
digests again. Split diagnostic formatting alone from single-pass
digest folding with no observer. All 16 fixture combinations matched
full reachability, direct membership and exact diagnostic/observer
output in ordinary and race lanes. Unobserved order is normalized
only across sessions; within-session order and multiplicity hold.
Valid, mixed malformed, all malformed, and empty controls are explicit.

Four A/B/C/A whole-mark samples per width, valid parts alias real
verified payloads. Medians:

| Added parts | Stock before | Diagnostic only | Combined | Stock after |
|---|---:|---:|---:|---:|
| 257 bytes allocated | 115,840 | 102,120 | 95,928 | 120,116 |
| 8,193 bytes allocated | 1,549,488 | 829,760 | 624,888 | 1,545,248 |
| 8,193 allocation count | 32,753 | 8,421 | 225 | 32,751 |
| 8,193 elapsed (ms) | 3.88 | 2.29 | 1.48 | 3.59 |

Combined saves about 60% of bytes in all four large pairs; the
small elapsed comparison is mixed. These are local marks after
capturing multipart roots, not a signed writer-tail measurement.
No change to lifetime state or the Store.mu capture. [MA3298](../ma3298/PLAN.md)
qualifies the optional one-stamp standalone patch separately.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
