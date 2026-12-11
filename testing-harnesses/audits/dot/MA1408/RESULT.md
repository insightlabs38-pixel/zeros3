# MA1408: compare staged index to expected entries without retaining a second list

Test-only ordinary offline publication path. Use the validated on-disk index scan to check exact expected entries, duplicate membership and writer digest, then run the same complete header/decode/digest/body proof over the existing expected entries. Check the file identity on normal publication. No trusted-record or decode shortcut.

| Fixture | Entries matched in the index stream | Whole-repack allocation | Median wall | Prototype faster |
|---|---:|---:|---:|---:|
| Many small output packs | 6,400 | 125.71→125.33 MB | 337→324 ms | 3/5 |
| Many large-record packs | 561 | 81.88→81.86 MB | 430→431 ms | 1/5 |

All 20 verified native reopens and sampled objects matched, including exact pack IDs. This saves the expected small materialisation cost but did not show a robust whole-repack gain. Keep it experimental; current priority is the smaller proof-buffer change, without this additional staging-specific path.
