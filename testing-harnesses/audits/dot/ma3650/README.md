# MA3650: whole prune pipeline on identical archive clones

Three A/B/A rounds per shape on unchanged DF104/105 vs the
composition of MA3620/3628/3644/3646/3648. Both executables
built from the same pinned owner and each run starts with an
identical journal. All 36 cases matched ordered selections,
frame counts, reopened current bodies and retained-version
IDs, seqs and ETags in the reported digest. No protected run
wrote the journal. The dense 8,320 selection wrote two frames
and exactly 330,359 logical / 331,776 allocated bytes in all
nine cases. Individual patch race/producer receipts remain
separate; this is not a qualification of a composed patch.

Two stock medians vs candidate, milliseconds and decimal MB:

| Fixture | Plan ms | Plan MB | Apply ms | Apply MB |
|---|---|---|---|---|
| All protected | 1.85–1.86 → 0.31 | 3.02 → 0.001 | no write | 0 |
| 8,320 dense | 2.73–3.32 → 3.51 | 4.16 → 6.05 | 9.38–9.39 → 9.44 | 12.15 → 12.11 |
| Wide, cold memo | 1.70–1.71 → 0.45 | 2.88 → 0.001 | 3.77–3.80 → 2.55 | 4.20 → 2.89 |
| Wide, warm memo | 1.40–1.50 → 0.35 | 2.88 → 0.001 | 3.91–4.09 → 2.21 | 4.99 → 3.68 |

Wide warm apply timing beat both controls in all three pairs;
cold beat both twice. Dense apply timing and reopen comparisons
are inconclusive. Do not ship the all-history route unchanged:
dense plan allocation increased in all three pairs. Qualify a
bounded dense fallback separately. No disk saving claimed.
