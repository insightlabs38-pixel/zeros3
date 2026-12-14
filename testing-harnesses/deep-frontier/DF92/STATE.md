# DF92 state

- Owner token: df92-cc8ae1fdca55
- Role: DF92 contributor (physical inventory and dead-file discovery) and designated DF92/DF93 integrator; sole publisher of the pair to research/next.
- Baseline (shared with DF93): research/next 9bbd2c9effb105864808a303958a8ee83587a633 (DF91_COMPLETE; DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED at 690e79c4; DF91 lease released; DF91 authority PASS on 6d79c801, fast PASS on fd69d774).
- Lease (pair coordination): active, expires 2026-12-14T06:30:00Z.
- Status: DF92_READY. Frozen candidate 06345bd4fe934a2aa954e7a350d82e584f285b7a (engine f525099d: looseInv, manifest inventory, shard directory reclamation under shardMu; source map and rgProducerSource regenerated). Focused regression on f525099d: native PASS, retire-all PASS (raw/focus-*.txt, selector inside), targeted race PASS (raw/race.txt). validate.sh lanes are run only by the integrator on the frozen integrated tree.
- DF93 boundary (agreed by scope, recorded here for DF93): no shared helper. looseInv is maintenance-owned (under maintMu), holds names not sizes and is never proof of absence; DF93's exact stats/inspect/diff keep their full walks. DF93's diff touches no physical enumeration path (checked against research/df93 bd3fdfd6); a trial merge conflicts only in the source map / rgProducerSource, regenerated at integration.
- Integration: DF93_READY 7bd76318 received (same baseline); merged on research/df92-93-integration, integrated tree 7c9f1412 frozen (source/test maps and rgProducerSource regenerated; combined check TestDF92DF93Combined). Running: combined affected regression (both lanes), validate.sh fast, validate.sh authority.
- Remaining: (DF93_READY received) integrate on research/df92-93-integration (regenerate source map and producer identities, combined check, validate.sh fast and authority once each on the frozen integrated tree); publish to research/next by non-forced fast-forward; close with DF92_COMPLETE DF93_COMPLETE DF92_DF93_INTEGRATED.
