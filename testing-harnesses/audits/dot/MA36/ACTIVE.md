# MA36 active: allocation and copying during verified locator scans

- Started 2026-12-05T00:42:40Z; run token 8fad208e01c4093ef9d2f28a reserved through 2026-12-05T01:27:40Z.
- Parent 1c4109f6dac33bd77e6e84f9d9af1f07140b1128 (LR25). Retain stock DF38 7a97e801e273c9a56317590a25b14cfd5549bb70 for baseline.
- Independently compare cursor-owned row scratch, direct buffered row view, and run-length-aware buffer sizing. Measure complete physical row verification, per-run and full-scan CPU/heap, normal signed-read/maintenance integration, and separate small/multi-level and update/reopen effects. No skipped validation or format change.
