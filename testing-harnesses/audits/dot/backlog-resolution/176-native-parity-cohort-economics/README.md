# 176: Lifetime-aware small-pack protection cohort economics

Independent DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. DF141 found substantial small-pack protection overhead and deferred grouping until lifecycle evidence. This study uses actual native packs and retirement, not estimated pack lifetimes. Six epochs per case; each epoch publishes six distinct native rooted packs of 128KiB–approximately 1MiB from real CLDR/CRD and held-out ZeroS3 ELF content; held-out shapes vary and are larger/differently distributed. Three externally fixed expiry patterns: same birth cohort, mixed lifetimes, and long-lived packs with a short-lived member. Normal object deletion, explicit historical prune, and actual maintenance GC; inventory uses physical surviving pack files. Every epoch checks retained native object bodies and native deep verification.

The group-pricing experiment uses native DF141 protection geometry/allocation calculations: 16 maximum data columns, 2 parity, 16KiB slices and 512KiB minimum local column. For concatenated member packs it enumerates feasible geometry with conservative recoverability constraints (preserve each small member's full loss tolerance and each larger member's existing contiguous damage span), otherwise retains independent per-pack sets. Group formation knows only birth epoch and pack sizes, never future expiry. Immutable group membership is compared every epoch; changed groups charge full modeled data reread and new parity bytes. Independent per-pack sets; same-birth groups, up to 8MiB; global birth-ordered fill up to 8MiB. This is an exact native geometry price over actual inventory, NOT a new on-disk format, encoded group, repair qualification or actual I/O measurement. Additional group membership records, indexes and transactional retirement metadata must be charged in a real prototype.

Relative to independent per-pack protection (1.0), summed parity byte-epochs, modeled full encode reads and modeled parity writes:

| Data/expiry | Birth parity | Birth reads | Birth writes | Global parity | Global reads | Global writes |
|---|---:|---:|---:|---:|---:|---:|
| CLDR birth |0.494|1.000|0.494|0.248|2.008|0.538|
| CLDR mixed |0.588|2.372|1.353|0.261|2.636|0.688|
| CLDR long |0.495|1.477|0.730|0.231|3.453|0.799|
| ELF birth |0.417|1.000|0.430|0.276|2.107|0.610|
| ELF mixed |0.539|2.367|1.223|0.290|2.630|0.763|
| ELF long |0.439|1.487|0.671|0.252|3.047|0.797|

Birth grouping can save 41–58% parity byte-epochs, with no extra data read when whole cohorts expire together, but mixed lifecycle costs 2.37× encode reads and 1.22–1.35× parity writes. Global fill saves 71–77% parity byte-epochs at 2.0–3.45× modeled encode reads. Initial fixed-geometry replication across both corpora was identical by design; the second study varies ELF physical pack sizes. Actual inventory/deletion and independent data verification pass all 36 epochs in each run. Initial harness open refusal was correctly respected; switched the local test fixture to the native maintenance-owner constructor, no owner check bypass.

Relevant literature: [StripeFinder (HotStorage 2020)](https://www.usenix.org/system/files/hotstorage20_paper_maheshwari_update.pdf) finds smaller shared metadata can increase updates through read-modify-write; [ACOS (FAST 2026)](https://www.usenix.org/system/files/fast26-baron-updated.pdf) describes parity recomputation after immutable container compaction; [MiDAS (FAST 2024)](https://www.usenix.org/conference/fast24/presentation/oh) motivates age/lifetime grouping rather than unconditional fill. These systems differ in geometry and failure model; this study does not transfer their reliability claims.

Held as a general default. A cohort with demonstrably correlated lifetime is worth an actual immutable membership/repair experiment, with full group manifest and recovery costs, exact safe retirement and rewrite threshold. Frozen groups can keep older membership until a measured retirement threshold, reducing rewriting at a retention cost; price that independent experiment before any native format. Global regrouping is not a good default. No accepted native patch; no cumulative work.
