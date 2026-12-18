# Combined qualification: fast receipt

Pinned engine `768c997436e2e838eb698f16e8219aacca7e8711` at qualifying head `6c7eb12546436a7e0d242c18497b3a0825f8984b`. Unchanged `scripts/validate.sh fast`: **2,136 pass, 292 skip, 0 fail**. 2,114 results reused by the runner under the identical input identity.

The first run was interrupted by a cloud reboot. On resume, the no-op repack test failed with a pre-reboot cached fixture (8/8), passed with a new cache (8/8), and passed again after quarantining only the stale disposable fixture images (8/8). Only the old clone's acknowledgement watermark differed on its first open after reboot. No test or production file was changed. A retry briefly overlapped authority in shared test scratch; the contaminated authority attempt is not qualification. Its serial retry is queued and the native persistence-loss coverage still requires a host that permits child tracing.

```json
{
  "git_head": "6c7eb12546436a7e0d242c18497b3a0825f8984b",
  "git_tree": "5f587649c04facfdb7a2fd44883f4302d14aec12",
  "go_version": "go version go1.27.0 linux/amd64",
  "selected": 2428,
  "reused": 2114,
  "statuses": {
    "pass": 2136,
    "skip": 292
  },
  "test_binary_sha256": "6f2a1c425841e51f27a96f95479765d620cb6b582d4b03850a34596810f393e7",
  "fixture_hash": "879833a925c7cc286fb0878d",
  "exit": 0,
  "strict": false
}
```
