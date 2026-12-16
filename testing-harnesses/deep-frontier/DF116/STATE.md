# DF116 state

- Status: ACTIVE (even contributor; DF115 integrates and publishes).
- Owner token: df116-caaf27650dfc. Lease expires 2026-12-16T12:16:36Z (UTC), renewed by STATE commits.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE), same as DF115 claim 655ec80b.
- Corpora. Dev: d-pythia (pythia-14m fp16 steps 140k-143k, one key) and d-pythiax (same files, one key per
  step). Held-out, named before fetching: h-p31 (EleutherAI/pythia-31m steps 141000/142000/143000) and h-p70
  (EleutherAI/pythia-70m-deduped steps 142000/143000), each built per-key and cross-key.
- Latest verified checkpoint: lab harness (code/), baseline cost map on d-pythia default/hot and d-pythiax.
  Hot rejects every ZN7 option after ~6 s of dry encodes/reads (15.7 s CPU, nothing applied); cross-key
  checkpoints get no ZN7 option (region discovery nominates nothing for model files).
- Remaining: ZN7 read-budget prescreen; key-independent (layout family) ZN7 nomination preserving the newest
  rule; rest of A/B/C cost map (selected-ZN7 double encode, other families, controls); D qualification
  evidence, interface note for DF115, DF116_READY.
