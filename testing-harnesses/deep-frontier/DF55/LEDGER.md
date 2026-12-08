# DF55 ledger (append-only)

## Pins
- Source: research/next cab7cb4d (DF54 close, DF54_PARTIAL); engine zeros3.go sha256 prefix dd7524ab
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0. Duet evidence: audit/df-f7-f14 F24 close 50ec6ae2 (read only).
- Run token: 288813abc37ec15cb8b1dbe8ef6c5331 (claimed 2026-12-08T08:02:16Z, lease 45 min)

## Milestones
- 2026-12-08T08:02:16Z claim (lease until 2026-12-08T08:47:16Z)
- 2026-12-08T08:06:10Z D55-V: F24-001 reproduces on DF54 dd7524ab via real signed requests (raw/dispatch/repro-df54-dd7524ab.txt): DELETE ?versionId=<never issued> -> 204, current deleted, gone after keep-versions-0 passes. Same class found in dispatch: DELETE ?tagging deletes object, PUT ?tagging replaces bytes with XML, DELETE /b?cors deletes empty bucket, PUT ?versioning -> 200. Batch DeleteObjects already refuses per-key VersionId; copy source already refuses versionId.
- 2026-12-08T08:06:10Z D55-V implemented: refuseUnsupportedQuery before dispatch (malformed query 400, non-"null" versionId 400, unsupported subresources and partNumber-without-uploadId 501); tests TestDF55* (lease until 2026-12-08T08:51:10Z)
- 2026-12-08T08:14:52Z D55-V boto3 1.35.36 replay (raw/dispatch/sdk-*): on dd7524ab GetObject/HeadObject VersionId=<hist> served current bytes, DeleteObject VersionId deleted current, PutObjectTagging/PutObjectAcl replaced bytes (123/0 B), DeleteObjectTagging deleted, PutBucketVersioning OK, DeleteBucketCors deleted empty bucket; candidate refuses all (400/501), state intact, VersionId=null serves current.
- 2026-12-08T08:14:52Z D55-O operability: F24-004 offline gc/repack fail on any failed seal (errMaintenanceIncomplete); F24-005 EMFILE/ENFILE/ENOMEM -> 503 SlowDown, not "corrupt"; F24-006 retried release recognised via tombstone (AlreadyReleased, registry unchanged; DF38 crash test assertion updated from "error" to "recognised and unchanged"); F24-008 pack-*.tmp older than 15 min removed at segment-owner open (lease until 2026-12-08T08:59:52Z)
- 2026-12-08T08:23:35Z F24-005 real serve under prlimit nofile 16, 60 concurrent GETs x3 (raw/emfile): dd7524ab InternalError "manifest unavailable or corrupt ... too many open files"; candidate 177 x 503 SlowDown, 3 x 200.
- 2026-12-08T08:23:35Z D55-R scan windows (F23-P1 rebased, format-2 header fix by delegated map, bounded): 4 MiB windows, <=2 per scan, process budget 64 MiB (over budget -> pre-DF55 direct read, never blocks), cancel+wait on drop/Close, pooled buffers; checkPackRecords forward reader skips gaps > window with one small GET instead of downloading them.
- 2026-12-08T08:23:35Z D55-D NEW DEFECT: verify -deep chunk pass read offloaded records through the remote page/disk cache; warm cache + damaged remote payloads -> 4 of 6 reported (cold control 6/6). Fix: deep pass streams each offloaded pack holding a referenced chunk once, uncached, through verifyPackFile; chunks with a copy in a passing pack proven; failing pack's cached pages invalidated and chunks re-read; verifyPacks reuses verdicts (no second stream). Supersedes F23-P2 lookahead (not integrated). (lease until 2026-12-08T09:08:35Z)
