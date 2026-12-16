# DF116 state

- Status: ACTIVE (even contributor; DF115 integrates and publishes).
- Owner token: df116-caaf27650dfc. Lease expires 2026-12-16T13:23:51Z (UTC), renewed by STATE commits.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE), same as DF115 claim 655ec80b.
- Corpora. Dev: d-pythia (pythia-14m fp16 steps 140k-143k, one key) and d-pythiax (same files, one key per
  step). Held-out, named before fetching: h-p31 (EleutherAI/pythia-31m steps 141000/142000/143000) and h-p70
  (EleutherAI/pythia-70m-deduped steps 142000/143000), each built per-key and cross-key.
- Latest verified checkpoint: engine changes committed with TestDF116* (screen differential oracle, family
  lifecycle, raw-sample slices): ZN7 read-budget screen, layout-family nomination, slice raw sampling, ZN7
  containers encoded before their bases change form. queue2 (cand5) running: h-p70x default 432 -> 70 s CPU,
  216.5 MB; h-p70 hot realized 298.5 MB = planned (was 332.4); h-p70x hot 269.4 (was 337.3).
- Remaining: ZN7 read-budget prescreen; key-independent (layout family) ZN7 nomination preserving the newest
  rule; rest of A/B/C cost map (selected-ZN7 double encode, other families, controls); D qualification
  evidence, interface note for DF115, DF116_READY.
