# MA115: CLR section and identity allocations

**EFFECTIVE for allocation.** Select direct batched physical section assembly, streamed signature normalization, and typed row keys. These make the same canonical native decisions with fewer temporary arrays. Preserve the other variants as controlled experiments. No wire, retention, or user-visible format change.

| Whole native operation | Base → selected allocated bytes | Allocation count |
|---|---:|---:|
| Newtonsoft 13.0.4 encode | 31,005,992 → 28,490,954 | 83,722 → 39,260 |
| System.Text.Json 10.0.4 encode | 31,434,792 → 28,912,466 | 85,862 → 41,555 |
| Immutable 10.0.4 encode | 14,060,053 → 12,962,002 | 35,358 → 12,854 |
| Newtonsoft 13.0.4 decode | 21,869,349 → 20,535,109 | 69,736 → 25,601 |
| System.Text.Json 10.0.4 decode | 22,244,984 → 20,896,837 | 70,440 → 26,459 |

- **Sections:** generate retained payload coordinates directly, preserve the old sort's equal-position behavior, and use an ordered cursor only when the region list supports it. Newtonsoft 1,563,337→382,552 B and 374→47 allocations in the stage. Native coordinates, overlapping candidates, opaque sections and unsorted-geometry fallback remain exact.
- **Signatures:** write the same tag, normalized references and byte spans to SHA-256, without the temporary normalized copy. Newtonsoft's stage 905,705→312,336 B and 16,911→6,490 allocations; exact capacity saves less. The bounded signature scratch and byte-wise body lookahead did not beat their controls and are not preferred.
- **Row keys:** pass strings, IDs and scalars as typed parts and hash the exact previous wire-independent identity input. Counts fall 66.93% and allocated bytes 24.92% by median across four authentic release contexts. Prefix-only and shared string leaves were separate controls; unused private row helpers were removed from the final source.
- **CPU:** do not infer whole-operation speed from isolated savings. The cleaned matched process CPU median was 1.016× versus stock and stock A/A 1.014×. Individual encode/decode times varied; allocation counts and byte receipts were stable.
- **Proof:** 362,706 native item coordinates, 3,600 synthetic geometry cells, 41,477 predictor positions and their 48 ordered native reader calls, 18 identity/work receipts plus length-prefix boundaries, and all 174 native wire cells exact. Scope race also reproduced the 42 selected native wire entries. [Reproduce](REPRODUCE.md); [isolated stages](raw/summary.tsv), [key alternatives](raw/keys-summary.tsv), [whole operation](raw/final-native-summary.tsv).
