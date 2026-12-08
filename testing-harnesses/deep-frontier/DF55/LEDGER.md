# DF55 ledger (append-only)

## Pins
- Source: research/next cab7cb4d (DF54 close, DF54_PARTIAL); engine zeros3.go sha256 prefix dd7524ab
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0. Duet evidence: audit/df-f7-f14 F24 close 50ec6ae2 (read only).
- Run token: 288813abc37ec15cb8b1dbe8ef6c5331 (claimed 2026-12-08T08:02:16Z, lease 45 min)

## Milestones
- 2026-12-08T08:02:16Z claim (lease until 2026-12-08T08:47:16Z)
- 2026-12-08T08:06:10Z D55-V: F24-001 reproduces on DF54 dd7524ab via real signed requests (raw/dispatch/repro-df54-dd7524ab.txt): DELETE ?versionId=<never issued> -> 204, current deleted, gone after keep-versions-0 passes. Same class found in dispatch: DELETE ?tagging deletes object, PUT ?tagging replaces bytes with XML, DELETE /b?cors deletes empty bucket, PUT ?versioning -> 200. Batch DeleteObjects already refuses per-key VersionId; copy source already refuses versionId.
- 2026-12-08T08:06:10Z D55-V implemented: refuseUnsupportedQuery before dispatch (malformed query 400, non-"null" versionId 400, unsupported subresources and partNumber-without-uploadId 501); tests TestDF55* (lease until 2026-12-08T08:51:10Z)
