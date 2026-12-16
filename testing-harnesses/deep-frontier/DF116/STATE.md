# DF116 state

DF115_COMPLETE DF116_COMPLETE DF115_DF116_INTEGRATED (even contributor; integrated and published by DF115, see
DF115/STATE.md and DF115/raw/qualification.txt).

- Owner token: released (was df116-caaf27650dfc).
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE), agreed with DF115 (claim 655ec80b).
- Candidate: 669d3241842f487098aeb7f9237cb364c15269dc (research/df116). Commits after it change only this STATE.
- Lease: released at DF116_READY.
- Receipts: TestDF116* (screen differential oracle, family lifecycle/transfer, raw slices, loose compression),
  TestDF110ZN7GlobalOption and TestDF45ProducerIdentity on the candidate (raw/focused-final.txt); focused lanes
  DF24/28/32/41/45/53/72/84/85/101/105/109-111/114/116, F39, AuthorityZN7 on the final engine (raw/focused2.txt);
  targeted race on the family, ZN7 and loose tests (raw/race.txt). No full gates on a contributor candidate.
- Evidence: README (cost map, A/B, held-out h-p31/h-p70 per-key and cross-key, controls), raw/builds, raw/queue*.
- Interfaces (README "Interfaces"): no persistent format or plan-cache key change. The ZN7 screen reads
  rgReplayCost[rgReplayZN7] (a DF115 refit flows through). writeBlob/zn7Encode stage pieces via authPieceSink
  (packSink for large records). Report fields zn7.screened, zn7.family; prepared_encodes counts ZN7 ahead encodes.
- Integration gaps: merging research/df115 (855bbb6a) conflicts only in the generated rgProducerSource line;
  regenerate it (ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity) and the Source map (DF106 tocshift.py / toc
  check) from the combined source. Combined test gap: DF115's hard-page memo and DF116's pack-staged authority
  pieces were not run together (Parquet hard-codec reps over records written through packSink); the integration's
  fast/authority gates and TestDF115*/TestDF116* together cover it.
- Remaining work: none. Future research: IDEAS.md.
