# DF116 state

- Status: ACTIVE (even contributor; DF115 integrates and publishes).
- Owner token: df116-caaf27650dfc. Lease expires 2026-12-16T12:37:16Z (UTC), renewed by STATE commits.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE), same as DF115 claim 655ec80b.
- Corpora. Dev: d-pythia (pythia-14m fp16 steps 140k-143k, one key) and d-pythiax (same files, one key per
  step). Held-out, named before fetching: h-p31 (EleutherAI/pythia-31m steps 141000/142000/143000) and h-p70
  (EleutherAI/pythia-70m-deduped steps 142000/143000), each built per-key and cross-key.
- Latest verified checkpoint: queue1 (raw/queue1.log, raw/builds): ZN7 read-budget screen (hot d-pythia 15.0 ->
  8.0-9.9 s CPU, same plan) and layout-family nomination (d-pythiax 113.6 -> 87.3 MB, h-p31x 184.0 -> 165.5,
  h-p70x 337.3 -> 250.4) in the working tree (not yet committed as tested). Found: h-p70x cand apply 200 s when
  the ZN7 base became rep-model in the same pass; fp32 rep-model planned 269.0 MB, realized 337.3 (CDC 327.1).
- Remaining: ZN7 read-budget prescreen; key-independent (layout family) ZN7 nomination preserving the newest
  rule; rest of A/B/C cost map (selected-ZN7 double encode, other families, controls); D qualification
  evidence, interface note for DF115, DF116_READY.
