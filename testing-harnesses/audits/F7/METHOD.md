# F7 method

Source pin: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close; `zeros3.go` identical to the DF26 tested engine
`a477f50`). Toolchain Go 1.27.0 linux/amd64; one 4-vCPU VM shared with the F8 audit session (no timing conclusions
are drawn). Tests run from detached worktrees of the pin with `code/zeros3_f7_*_test.go` copied in (`code/overlay.sh`);
the engine file is never modified except in the separate patch worktree. Full suite NOT RUN; race detector NOT RUN.

Evidence classes used below: **[S]** source inspection, **[E]** reproduced real-engine behaviour (package test or the
real binary over SigV4 HTTP), **[R]** independent reference/model, **[F]** bounded fuzzing, **[X]** existing project
test re-run at the pin as a receipt.

## A. Trust chain (zeros3.go line numbers at the pin)

- Served reads: `openObjectReader` 62382 and `manifestBytes` 78160 read chunks through the store verified-chunk cache
  (`chunkCache` 39358; default 32 MiB). Served authority reads use `newAuthCtx` 75916 (cache set). [S]
- Proofs: `authProve` 78255 / `authProveContext` 78274 / `authProveWithOutput` 78278 build `newAuthScanCtx` 75926
  (cache nil, not ranged) and compare the whole reconstruction's SHA-256 with the record. The CLI `authority` sets
  `ZEROS3_CHUNK_CACHE_MIB=0` unless set (83851) and takes the exclusive store lock for mutating subcommands (83883);
  `AuthorityOptimize` has no server caller. [S]
- Optimizer apply `rgGraph.apply` 89530: `encodeFor` 89893 encodes from `manifestBytes` (through the cache) or a
  retained plan blob, checks `sha256(blob) == o.sum`, writes, proves (fresh reads of bases), then publishes.
  `authPublishChecked` 75680: `authCheckClosure` 75774 (base records exist, size/depth, components present and of
  the right length), format, `authRecordFeatures` 107088, `ensureFeature` 107180, then the record. [S]
- DF23 partial remote reads: read index ("ZSRI", 37929) bound by SHA-256 kept in the local sidecar
  (`remoteBody.readIndex` 38125); `readPackedSpan` 9548 never trusts remote tables, checks raw-page SHA-256 or the
  per-block SHA-256 of decoded output; dictionaries are SHA-checked; disk page cache is CRC-slotted and re-verified;
  `remoteRecall` 38873 verifies the whole pack and its id. Staged packs are fully decoded with checks
  (`verifyPackFileReport` 3436) before `publishCheckedPack` 31045, which raises packlzrc/packblk/preset first. [S]
- Fingerprint-run locator: `locRunLevel.rows` 5808 compares full digests read from the run rows. [S]
- Residual copies: `xdDecodeFrameWith` 75104 bounds every op against base and residual lengths and checks the frame
  ends exactly; served execution `authExecState.exec` 77099 applies residuals after base reads. [S]
- Decoded-window cache (B9, 93728): opt-in; ranged reads of gzip/zstd/zip/exe representations only; key is the
  representation object digest plus window index; CRC-32C per window; whole reads and proofs never use it. [S]
- DF24 plan cache: cached options go through `encodeFor` + proof + `authPublishChecked` like fresh ones;
  settled-partition signature `partSig` 88186 binds executable params, policy, node flags, options and component
  placement; a settled skip leaves proven records unchanged. [S] + DF24 tests passing at the pin. [X]

## B. DF24 stale verified content (F7-001, F7-003)

`code/zeros3_f7_rot_test.go` TestF7RotSameProcess: DF24 lab, dry optimize, pick a base and a chunk only that base
holds, warm reads, corrupt the chunk in whichever layout holds it, confirm `casRead` now fails, apply without the plan
cache, then: read every content (exact / wrong / fail), fresh scan-context proofs of records on the rotten base,
reopen, reclaim, deep verify. Run with the chunk cache on and off (`F7_ROT_NOCC=1`). [E] DF24's own
TestDF24PlanCacheCannotHideRot re-run with DF24_ROT_SAMEPROCESS=1 (fails) and with ZEROS3_CHUNK_CACHE_MIB=0 (passes). [X]

## C. Format and fence challenges

- Residual copies: `code/zeros3_f7_resid_test.go` TestF7ResidualRangedDifferential (12 seeds x 3 bases, 400 random
  ranges each, served ranged exec vs whole engine decode vs the independent `df25RefDecode`) [E][R];
  FuzzF7ResidualRanged 120 s on adversarial envelopes over fixed bases (accepted envelopes must match the reference
  and ranged must equal whole) [F].
- Feature floors: `code/zeros3_f7_feature_test.go` hides the first delta piece only between `hookAuthBeforeFormat`
  and `hookAuthAfterFormat` (a transient read error after the closure check), then checks FORMAT.json against the
  published envelope versions, then retries without the fault. Before/after the candidate patch. [E]
- Signed ranges: `code/http_ranges.sh` with the real binary: SigV4 PUTs, `authority optimize -apply -archive`,
  restart, 2,133 signed Range GETs per pass (boundaries at 16 KiB / 64 KiB / 1 MiB, suffix and open-ended ranges,
  random spans), compared with the fixtures; once with the chunk cache on and once off; then `verify`. [E]
- LZRC, read index, disk cache, locator: existing DF21/DF23 damage/fault/differential tests re-run at the pin. [X]

## D. Mapping

F7-002 → DF27 (format/fence correctness); F7-003 → DF29 (observability of media faults); F7-001 test hygiene →
DF26 follow-up. F8 owns remote deletion ordering and was not examined here.
