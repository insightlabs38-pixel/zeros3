# LR598: independently bound source bytes and actual staged replacement bytes

Same DF79 cohort shapes, exact source fixture, rotations and checks as LR597. Compare the existing maintenance source-byte selector (23 MiB charged) with a ratio greedy selection and an exhaustive small-set selection that price **both** 23 MiB source and 7 MiB likely staged bytes. All arms passed through the native hard staging-size cap; this is a direct carry/replacement experiment, not the full online maintenance loop. All 588 whole fixture survivor range checks passed after reopen.

| Data | Source-only selector with hard staging limit | Dual greedy bytes freed / written | Dual exhaustive bytes freed / written |
|---|---|---:|---:|
| Independent | Safely staged nothing durable; 0 packs removed | 14.99 / 3.94 MB | 14.99 / 3.94 MB |
| Source-derived | Safely staged nothing durable; 0 packs removed | 9.90 / 4.41 MB | 11.28 / 7.06 MB |

The source-only candidate lists predicted 8.67 MB and 8.18 MB of outputs, beyond 7 MiB; native refused all replacements without deleting old packs. It may have written temporary bytes before refusal, so zero published bytes is not zero I/O. The tested joint plans completed within both limits and preserved the exact fixture. Source-size charging is the current budgeting metric, not measured device bytes read; staged cap limits file lengths, not ext4 physical allocation.

No production selection changes. Follow up in the real maintenance loop before proposing wider behavior. Reproduce with the LR596 pinned corpus and `go test -short -v -count=1 -run '^TestLR598TwoBudgetRepackOptions$'` via ext4 **GOTMPDIR**.
