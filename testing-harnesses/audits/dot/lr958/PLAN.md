# LR958: isolate peer byte counters
LR956's projection pair runs both peers concurrently. Its shared
discovery-byte counter was a test-harness race, not an engine
failure. Use independent per-peer counters and add after the
existing join. Repeat the discovery measurement in both normal
and race because the old summed bytes may have lost increments.
Do not repeat the independent randomized and signed FB16 checks
that already passed both phases on the unchanged owner. Keep old
focus/race attempts for provenance and no production change.
