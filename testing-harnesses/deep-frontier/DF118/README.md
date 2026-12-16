# DF118: remote physical lifecycle and economic reclamation

Even contributor to DF117 (integrator). Baseline research/next `36c8ab25` (DF115_DF116_INTEGRATED).
Evidence categories are never mixed: **counted** = requests and bytes at the in-process loopback S3
endpoint (DF22 remote, disposable); **modeled** = counts times explicit illustrative prices
(`code/sum.py`; F36's shapes: "standard" 0.023/GB-mo, free read-back, 0.0004/0.005 per 1000 GET/PUT;
"archive" 0.004/GB-mo, 0.03/GB read-back, 0.01/0.02 per 1000, 90-day minimum). Not bills; no real
provider, credentials or billable resource were used.

## Engine changes (zeros3.go)

1. **Retirement grace from the retirement (C, defect).** `remoteRetireStub` renamed `<id>.remote` to
   `.remote-retired`, and a rename keeps the mtime: collect took the *offload* time as the retirement
   time, so any object offloaded more than `remoteGrace` ago was deleted at the first collect after its
   stub was replaced, with no reader-drain grace. Now the sidecar is stamped before the rename (a crash
   between the two leaves a live sidecar with a newer mtime, which nothing reads), and collect's
   stub-less path stamps too. `TestDF118RetireGraceFromRetirement` fails on the baseline and passes.
2. **Object-level cost rule (A).** Optional `cleaning` prices in REMOTE.json (`remote init -cleaning
   '{...}'`; `none` removes; re-init keeps them). With prices, `remoteCleanSelect` decides per remote
   object with F36's cb inequality, rederived in `remoteCleaning.clean`:
   `dead·min(H, max(age,1w)) > 2·K·live + R0 + size·max(0, MinDur−age)` (byte-weeks; K = read-back over
   weekly storage, R0 = 3 GET + 2 PUT, H default 52 weeks). Live bytes are exact: each member pack's live
   records with framing (`livePhysical`), unknown members whole, gone members zero (the old member-level
   rule counted a partly dead member as fully live, F33's zero-delete case). Age is the stub's mtime
   (offload time); unknown is 0, the cautious side. Chosen objects have every live member rewritten
   through the ordinary `maintSelectPacks` candidates (no parallel cleaner), so the object retires whole;
   the DF72 raw screen no longer rewrites priced remote members (its gain counted dead bytes but not the
   read-back). **Without prices nothing changes** (the fixed `MaxLivePercent` rule and member-level
   compaction). Old readers ignore the field and keep the fixed rule; an invalid block fails `remote`
   loudly (no offload/collect), `remote init` validates first. Report: `remote_clean_objects`.
3. **Online small-pack bundle hold (B).** Online offload never bundled (F36 H6): each pass seals about one
   small cold pack and offloads it in the same pass, and packs of different passes have different prune
   cohorts. Now an online offload groups by arrival and holds back the last, still-gathering group while
   every member is below `BundleBelow`, the group is below `BundleTarget`, its oldest member is younger
   than `remoteBundleHold` (24 h) and the cold filesystem has twice its bytes above the floor; local bytes
   held are bounded by `BundleTarget` (8 MiB), not by time. `offloadCandidates` skips the reachability
   scan while only held packs exist and the idle runner is woken when the oldest falls due
   (`maintWakeAt`). Explicit `remote offload`/`tier rebalance` are unchanged. Verification is unchanged:
   full read-back with SHA-256 before any sidecar or stub.

## Results

**Bundle hold, generated seal-burst workload (`raw/lab-hold.jsonl`, 60 hourly passes of 3 new + 2 edited
50 kB keys, 1 delete, keep-last-1, 30 idle passes).** Counted: hold 0 → 60 PUTs, 42 objects, 526 GET/HEAD;
6 h → 13 / 8 / 234; 24 h → 5 / 4 / 147 (max 7.8 MB local, 0.23 GB·h local residency); 72 h → 1 / 1 (8.3 MB).
Modeled (26-week tail): standard 2.49e-3 → 1.93e-3 (0.78x), archive 8.61e-3 → 3.17e-3 (0.37x). Cross-cohort
bundles carry dead members (2 kB at 24 h, 2.2 MB at 72 h), which the cost rule or the fixed compaction
then prices. **Authentic histories at daily cadence** (hold 24 h vs 0, below): identical requests and
objects, a pack held one day, at most 0.6 MB: neutral. The gain needs passes faster than the hold.

**Cost rule, authentic held-out histories (`raw/lab-hist.jsonl`).** This repository's own first-parent
commits, `code/gen_hist.py`: dev = research/next~120..~60, held-out = ~60..tip (60 commits each, one
virtual day per commit, keep-last-3, files ≤ 8 MiB incl. the 6 MB engine source). Counted and modeled:

| history | arm | deletes | GET MB | final MB | standard (tail 0 / 26 w) | archive (tail 0 / 26 w) |
|---|---|---|---|---|---|---|
| dev | fixed 50 % | 19 | 8.6 | 5.8 | 7.70e-4 / 1.57e-3 | 4.38e-3 / 4.51e-3 |
| dev | rule, standard prices | 8 | 12.1 | 6.4 | 6.99e-4 / 1.58e-3 | 4.14e-3 / 4.30e-3 |
| dev | rule, archive prices | 7 | 7.3 | 6.9 | 6.81e-4 / 1.62e-3 | **3.51e-3 / 3.68e-3** |
| held | fixed 50 % | 18 | 10.3 | 5.2 | 7.45e-4 / 1.47e-3 | 4.59e-3 / 4.72e-3 |
| held | rule, standard prices | 8 | 9.9 | 6.3 | 6.83e-4 / 1.54e-3 | 3.80e-3 / 3.95e-3 |
| held | rule, archive prices | 6 | 7.6 | 7.3 | 6.80e-4 / 1.65e-3 | **3.47e-3 / 3.65e-3** |

The archive-matched rule costs 0.76–0.82x the fixed rule under archive prices on both histories (and
`sum.py` omits the minimum-duration charge for the fixed rule's early deletes, so this understates it).
Under standard prices the matched rule is 0.91–0.92x at tail 0 but 1.01–1.05x at a 26-week tail: over
60 days objects are at most 8.5 weeks old, so the age-as-remaining-life term defers small dead objects,
and the tail treats that deferral as permanent. Where reads are free, the frontier is set by the horizon
and R0 against object size; in these tiny stores LIST/PUT request counts are comparable to storage. The
rule is only active when an operator configures prices, so this is a choice the operator makes, not a
silent default. Targeted unit checks reproduce F36's break-evens (`TestDF118CleanRule`: archive 0.08 live
for a 4 MB, 26-week object; near 1.0 where reads are free).

## Safety (C)

Offload and collect of one store are serialized (maintMu in serve; exclusive store lock for the CLI), so
S3 LastModified (multipart = initiation time) and server clock skew only shorten the life of an orphan
whose writer finished or died, never of a sidecar-named object. With change 1 the retirement grace runs on
the local clock (`max(LastModified, local stamp)`), so skew cannot shorten it. A verified local copy
precedes every retirement (rewrite order unchanged; F36 crash sweep). Managed backup root manifests
(`collectOrphanRoots`) use LastModified and are DF119's.

## Tests and receipts

`zeros3_df118_test.go`: RetireGraceFromRetirement, CleanRule, EconomicCleaner (fixed vs archive vs standard
on partially live single-pack objects, exact reads + deep verify), OnlineBundleHold (held across passes,
idle wake due, one bundle, exact reads + deep verify), HoldSmallGroups. `TestDF31RemoteCompaction` pins
`remoteBundleHold = 0` (its `df31Converge` expects same-pass offload). Receipts: `raw/focused.txt` (native),
`raw/focused-authority.txt` (`ZEROS3_G1_RETIRE_ALL=1`; one load-induced TestDF80Readahead overfetch, passes
alone on baseline and candidate). Lab: `code/zeros3_df118lab_test.go.txt` (`-tags df118lab`), `code/sum.py`.
No full gates (contributor).

## Limits

Loopback endpoint only; histories are small (≤ 8 MB remote). Ages come from file times (stub mtime,
pack mtime): restoring a store copy resets them to the copy's time, which only makes the rule more
cautious. Carries already read through DF23's disk cache when its pages are local (Cumulus-style reuse
without assuming the bytes exist); the rule still prices a full download (conservative), since cache
residency at cleaning time is not predictable. Server-side copy, range proofs and rolling proof refresh are not built (F36: not material
or provider-dependent); see IDEAS.md.
