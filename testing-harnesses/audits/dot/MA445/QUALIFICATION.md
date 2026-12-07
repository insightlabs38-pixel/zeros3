# MA445: mixed histories and patch qualification

Put the three original histories in a single bucket, interleaving unrelated families so each key competes with other temporal and sketch candidates. Keep the explicit newest/survivor policy and disable the disposable analysis cache in both arms. The patch is exactly the one in MA445, not tuned on the zlib holdout.

| Stage | Stock allocated | Patched allocated | Old CDC parts kept stock / patched |
|---|---:|---:|---:|
| Three histories retained | 6,377,472 B | 3,764,224 B | 54 / 0 |
| Historical rows pruned | 3,207,168 B | 3,211,264 B | 0 / 0 |
| Pruned packs only | 3,182,592 B | 3,182,592 B | — |

All three historical outputs moved to exact relative representation of their own newest raw source. Reopen, live whole/range checks, full historical reads before prune, and deep verification passed. The mixed run expands 60 to 69 candidate encodes; observed optimizer elapsed 18.5→22.5 s. These are one-run cost diagnostics, not a general rate estimate. Separate tiny release cells saw a larger relative encoder increase (6→9). Retained-store saving is ~41%, not a survivor-storage improvement.

**Qualified on the DF48/MA443 overlay for review under the existing explicit policy.** Native affected controls, zlib holdout, mixed history, vet, standalone engine build, Lua targeted race, and baseline/candidate DF45 producer-identity checks passed. Main/source shipping branches and defaults are unchanged. This isn't a full-suite or DF49 integration claim. Prefer applying to a qualified DF49 overlay and rerunning the mixed test before adoption.

Reproduction uses LR222 Lua/nginx and official zlib snapshots from MA445/HOLDOUT.md. On the exact base and independently on the patched source: `LR222_INPUT=… LR236_INPUT=… go test -count=1 -run '^TestMA445MixedHeldHistory$' -v`; the fixtures and output compare across the two builds. Exact test source and logs are included.
