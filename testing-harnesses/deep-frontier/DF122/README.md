# DF122: offline repack verifies each carried record once
Baseline research/next 4b7e0994 (DF119_DF120_INTEGRATED). Even contributor; DF121 integrates and qualifies.

## Cost map (baseline, measured; raw/baseline-costmap-z3.txt)
- Offline gc + repack + compact on a closed store: repack is 85-95% of the CPU on every input; gc is the
  reachability scan and journal seal; compact is small. A churn repack decoded and hashed each carried record three
  times: before staging (`decodeCarried`, 14%), at publication (`verifyPackFile`, 15%), in the final gate (19%).
- Douglis et al. (FAST'17): copy-forward dominates physical GC there too, and copied chunks are not re-verified
  (integrity is checked at enumeration). ZeroS3 records are authenticated one by one, so one full decode against
  the digest per written record is kept, not zero.

## Change (zeros3.go, offline `repack` only)
- `repackStore` (exclusive lock until close) sets `packEncoding.sealProof`. Each staged replacement is verified as
  soon as it is staged (`sealStagedPack`: header, footer, index, every record decoded against its digest; the writer
  SHA check for an all-raw pack). The `FileInfo` taken first binds that to the sealed file (`sameSealedPack`: inode,
  size, mtime) before rename, after rename, and again before the gate, which then skips rereading the records of a
  replacement newly created at its path. Anything else keeps the full gate: an existing path, a changed file,
  rebalance (`dest`), online passes, the authority archive placement.
- Transported records (DF46/DF47 plain, preset, cold LZRC) are not decoded before staging; the sealed
  verification is their check. If it fails and a copied source record fails its own check, the batch is staged
  again with every payload checked (the old path); otherwise the run fails as publication did.
- Unchanged: DF47 live cover of kept contexts, every encode, gc, compact, formats, CLI flags. New JSON field
  `records_seal_proven` (omitempty). `carrySealProof=false` restores the previous path exactly (ablation arm B0).

## Measured: interleaved A/B, 4 rounds (A base, B candidate, A2 base, B0 ablation); raw/ab-main-*
Inputs fixed before measuring. Dev: z1 (synthetic zipf), psf/requests, django/db histories. Held-out: sqlalchemy
orm history, z4 (synthetic, other seed and shape). Medians of offline repack, B vs A:

| input | repack CPU | repack wall | alloc | A2/A CPU | B0/A CPU |
|---|---|---|---|---|---|
| z1 | 0.865 | 0.929 | 0.65 | 1.029 | 0.989 |
| requests | 0.883 | 0.954 | 0.75 | 0.994 | 0.979 |
| django | 0.835 | 0.916 | 0.65 | 1.009 | 0.989 |
| sqla (held-out) | 0.791 | 0.876 | 0.60 | 1.007 | 1.004 |
| z4 (held-out) | 0.841 | 0.916 | 0.63 | 0.997 | 0.989 |

Every run ended with verify -deep ok and exact reads. Wall trails CPU because staging is serial per batch. The lab
writes different bytes run to run (A vs A2 too); byte identity comes from the equivalence test. Committed binary
(raw/ab-final-*): z3 (503k carried records, 1 round) CPU 0.808, wall 0.869; sqla (2 rounds) CPU 0.774, wall 0.862.

## Tests run (focused, changed path; normal and ZEROS3_G1_RETIRE_ALL=1 lanes)
- `TestDF122SealedCarryMatchesGate` (plain, cold LZRC, raw, mixed preset): same pack files and carry counts as the
  full gate on copies of one store, verify -deep. `TestDF122SealedCarryRestagesDamage`: a damaged copied source is
  restaged and ends as the gate does (held, quarantined). `TestDF122SealedCarryFaultCuts`: a write to the
  replacement before publish, after rename or after indexing fails the run; nothing removed; a rerun is exact.
- `-run 'Repack|Carry|DF46|DF47|FB07|Quarant|Isolat|TestB5|TestDF122'`: ok in both lanes (DF46/DF47 SIGKILL cuts,
  TestPackCompression_RepackAbortsOnDamagedCompressedData's damaged-replacement abort contract included).

## Interface notes for DF121; thin spots
- Touches `carryLivePacksOnce`, `coldCarry` transports, `repackStore` and `RepackResult`; no root, reachability
  or gc change, so DF121's root interface is untouched. Final gates (validate.sh) were not run here.
- The binding is inode, size and mtime under exclusive ownership (as FB-07's sealed raw carry): a same-size write
  that restores mtime inside the owning process is not seen. Not measured: slow media or cold-heavy stores; the
  saving is CPU and allocation, not I/O. The locality and LFS cleaning papers were not re-read: layout and
  selection are unchanged.
