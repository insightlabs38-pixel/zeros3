# MA1439: bounded scratch for raw-pack probes

The experimental sampler validates every physical row and exact duplicate digest, then checks the published file name against the footer. It reuses decoded rows, cumulative byte positions and the digest-check workspace up to a bounded number of records. The sampling seed, visit order, payload reader, encoding and decisions are unchanged. Eight native fixture shapes gave exact savings, payload charges and budget outcomes across 64 comparisons, including nondefault record blocks, real pruning and seeded incompressible replacements.

| Same-pack warm probe | Stock bytes/op | Scratch bytes/op | Faster pairs |
|---|---:|---:|---:|
| curl, metadata only | 216,096 | 824 | 5/5 |
| nginx+jq, metadata only | 94,752 | 824 | 5/5 |
| curl, normal payload probe | 362,016 | 146,744 | 2/5 |
| nginx+jq, normal payload probe | 262,080 | 168,152 | 2/5 |

Metadata-only controls deliberately use a zero-byte budget. They expose the cost of structural validation, not a claim about the production scheduler calling a sampler with zero remaining budget. Normal probe time was mixed; allocation savings do not imply faster compression. These medians amortize warmed workspace and must not be applied to one-candidate or small-pack passes. The test-only full candidate is retained while inter-pack churn, fixed memory, and the one-candidate cost are checked further.
