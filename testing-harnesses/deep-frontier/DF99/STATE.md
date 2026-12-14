# DF99 state

- Owner token: released (was df99-803136340d04).
- Role: DF99 owner and pair-3 integrator; sole publisher of DF99/DF100.
- Baseline (shared with DF100): research/next 0fdbf475832f35958a30492e6ac991f73e5df0e1 (DF97_DF98_INTEGRATED).
- Lease: RELEASED at publication (pair coordination lease).
- Status: DF99_COMPLETE DF100_COMPLETE DF99_DF100_INTEGRATED. DF99_READY 3fc8b425. DF100_READY 1ef1136f (engine d8592b01), reviewed: snapshot codec, page writes, prune checkpoint, restore witness per the agreed contract (commitSyncRequest only). Integrated at f4014699 on research/df99-100-integration (discovery-field unions; authority imports refuse witness fields; source map and rgProducerSource regenerated, sums unchanged).
- Qualification on f4014699, each lane once (raw/integration-*): combined affected regression 728 tests native 685/43/0, retire-all 681/47/0; validate.sh fast 2031/292/1 (TestBulkReplicate_ThroughStandardReverseProxy, pre-existing load flake: integrated 9/460 vs baseline 10/460); validate.sh authority native 109/11/0, strict retire-all 2238/286/2 + 4 unexpected skips (TestFB10JournalCursorAndBenignX14 pre-existing load flake 0/120 vs baseline 1/120; TestDF92LooseInventoryConcurrentPublish known flake; the 4 skips were DF99 tests skipping under retire-all, fixed in the test file afterwards and rerun clean without skips in both modes; no lane rerun).
- Remaining: none for pair 3.
- Published: research/next 5e63f63e (non-forced fast-forward from 0fdbf475); this branch's renewal commits after DF99_READY change only STATE.
