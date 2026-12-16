# DF120 state

- Status: DF119_COMPLETE DF120_COMPLETE DF119_DF120_INTEGRATED (even contributor; integrated and published by
  DF119, see DF119/STATE.md and DF119/raw/qualification.txt).
- Candidate: 0a47f9fcef2a57f3ac23c0ae6035b65afb612ed4 (research/df120). Baseline: research/next
  ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED).
- Owner token: df120-9035b30b4e01 (recovered df120-9891bd6c6552 after its lease lapsed). Lease released 2026-12-16T23:27:11Z.
- Interfaces (README, Interface for DF119): optional ?manifest=<uuid> on GET /_zeros3/sync/chunks/<sha>;
  repair stats add bad_manifests, manifests_repaired, manifest_failures, scan; internal verifyReach,
  repairLocate/repairScan, casFlushFilesWith. No persistent format, CLI flag or bulk protocol change.
- Evidence: TestDF120* (12, incl. batch crash cuts) ok; 'Repair|Scrub|SyncChunk|Bulk|Manifest' ok 59 s;
  raw/b-ab-v2.jsonl (baseline 0/9 vs candidate 9/9 real lost-pack repairs; batch barrier faster than 0f5df777
  in 9/9 real pairs, neutral on syn3); raw/b-phases.txt; raw/c-*.jsonl (no engine coding feature);
  raw/a-manifest.txt (unpatched reader verifies a repaired store).
- Integration: four TestDF120 repair tests are CDC-specific under the authority lane (f8321d06, test-only).
- Open (IDEAS): manifest step is one request per manifest; same-domain lab only.
