# DF85: physical pack lifecycle, small-store convergence, reclamation economics

Baseline research/next 0796cc9ed. Evidence: raw/*.tsv (code/runs.sh; lab harness code/, tag df85lab).

**Problem.** Below segMinSealBytes (8 MiB) the active segment was never sealed online. Close re-adopts it,
so a small store kept raw records, dead versions and retired DF75 publication units forever. On F29
families this left 3.5-15x the footprint an offline repack reaches; anyhow, for example, stayed at 1.29 MB
against 160 KB offline. A universal low seal floor is no answer: at 4 KiB it made 2360 packs, 10.3 MB
allocated for 6.0 MB of content, slower opens and a worse read p99.

**Change 1: rent-or-buy seal (maintRotateQuiet).**
- A quiet segment under 8 MiB is priced by its gain: dead records (units included), plus the sampled
  compression saving of its live records (rawSampler over the segment's own entries), minus segPackCost.
- Sealed once gain >= archiveMinBenefit x size and gain x quiet time >= the 8 MiB rule's rent (0.25 x 8 MiB
  x 1 h): a 1 MiB gain after about 2 h quiet, 64 KiB after about 32 h; incompressible live data never.
- Quiet time is the segment file's mtime (no sidecar; restart-safe). The pass reports RotateDue and sets the
  idle key's due time, so the hourly runner stays idle until the rent is paid, then wakes. The 8 MiB rule,
  Close, the ack boundary and the opt-outs are unchanged.

**Change 2: online small-pack merge (maintMergeSmall).**
- Once a tier holds 8 live packs under 1 MiB, one pass merges the 8 consecutive in seal order (pack file
  time) with the fewest bytes.
- Tiered: about 2 rewrites per byte, fewer than about 9 small packs; neighbours in time rebuild the
  arrival-ordered pack the segment would have become, not DF21's epoch mix.
- Discretionary work (DF83 `optional`), ranked behind reclamation; same switch (RecompressRaw+Repack+Compress).

**Results (base -> DF85).**
- One quiet day: anyhow 1.29 MB -> 373 KB (164 KB after removals; offline 160 KB), lodash 5.96 -> 1.49 MB;
  untouched holdouts typebox 2.59 MB -> 537 KB, vuecore 4.80 MB -> 381 KB, open 15-18 -> 0.3-1.4 ms.
- 150 daily bursts: 9.20 -> 5.88 MB, 12 packs (rent alone: 138), byte-hours -48%, open 20 -> 3.5 ms; stress
  (3000 x 1 object, 6 h gaps): 4 packs (rent alone: 46); random data unchanged.
- Costs: about 40% more device writes on tiny stores, +8.5 fsyncs per burst-day (raw/fsync.tsv), GET p50
  +3-4 us on first reads after compression, equal warm; p99 within the A/A spread (raw/ab-low24h.txt).

**Reclamation (raw/reclaim.tsv; Zipf skewed churn with retention, 2 traces).**
- Against no partial repack, 50/75/90% live give +3/+11/+31% writes for -11..14/-21..23/-24..27% byte-hours.
- A ski-rental / LFS cost-benefit rule using pack age ((1-u) x age >= w x u; code/aged-seam.patch.txt)
  lands on the same frontier as a fixed threshold. Arrival-ordered packs mix hot and cold keys, so age
  carries no extra signal. Not adopted; MaxLivePercent stays the user's cap.
- Oracle: dead bytes are 27% of byte-hours at 50% and 15.5% at 90%, the bound for lifetime grouping of
  user writes (IDEAS). SepBIT's user-write/GC-write split is already native: carries write their own packs.

**Interfaces.** New: MaintReport.RotateDue and SmallMerged, segPrice, maintWakeAt, rawSampler.savingOf,
maintMergeSmall; maintNow and segRotateRentHours are test seams. segMgr.rotate is unchanged (look, then a
guarded seal). DF84: no delta/index code touched; maintSelectPacks gains optional merge candidates.

**Tests.** zeros3_df85_test.go covers rent timing, incompressible data until death, restart, the
idle-gate wake, the three opt-outs, merges with snapshots and overwrites, merge-run selection, and 13 kill
cuts (seal and merge). They pass in native and ZEROS3_G1_RETIRE_ALL=1 modes, as do DF20, DF37, DF59,
DF65, DF71, DF72, DF75, DF83 and FB05.
