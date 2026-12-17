# DF92 state

- Owner token: released (was df92-cc8ae1fdca55).
- Role: DF92 contributor (physical inventory and dead-file discovery) and DF92/DF93 integrator; sole publisher of the pair.
- Baseline (shared with DF93): research/next 9bbd2c9effb105864808a303958a8ee83587a633 (DF91_COMPLETE; DF89_DF90_INTEGRATED at 690e79c4).
- Lease: RELEASED at publication (pair coordination lease, was expiring 2026-12-14T06:30:00Z).
- Status: DF92_COMPLETE DF93_COMPLETE DF92_DF93_INTEGRATED. DF92_READY candidate 06345bd4 (engine f525099d); DF93_READY 7bd76318 (engine 7623d038). Integrated and tested tree 7c9f1412 on research/df92-93-integration: source/test maps and rgProducerSource regenerated from the combined source (producer sums unchanged); TestDF92DF93Combined added. Later commits are STATE/README/receipts only.
- Qualification on 7c9f1412 (raw/integration-*): combined affected regression native PASS and ZEROS3_G1_RETIRE_ALL PASS (selector inside), targeted race PASS, scripts/validate.sh fast PASS (1991 pass/292 skip/0 fail), scripts/validate.sh authority PASS (retire-all 2203 pass/282 skip/0 fail; native 109/11/0). Serving workload timing: raw/integration-serve.txt.
- DF93 boundary: no shared helper; looseInv is maintenance-owned, names only, never proof of absence; exact stats keep their walks.
- Remaining: none. Published by non-forced fast-forward of research/next from 9bbd2c9e.
