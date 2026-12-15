# F40: lifetime-aware physical layout, tier placement and compaction

Pin: research/next b82b981af (DF105 qualified tree 5dfb69ed5). Host: 4 vCPU, 15 GiB, ext4, go1.27.5.
Frozen spec: FROZEN.md (commit 2317dd74c, before any held-out data was fetched). Candidate:
patches/f40-lifetime-classes.patch (`MaintOptions.Lifetime`, opt-in; 167 engine lines + 147 test lines).

## Verdict

Do not adopt. Grouping carried records by predicted death time does cut stored byte-hours (9-12% on held-out
software histories), but it costs 12-19% more device writes, and at those writes simply raising
`MaxLivePercent` cuts more. On every held-out family with something to segregate, the candidate sits 2-7% above
the MaxLivePercent 50/60/75/90 frontier. Even a hindsight oracle with the same size guard only reaches 0-3% below
that frontier (post-freeze). The economic lever in this engine is the reclaim threshold, not the record order.
Advice for DF116/DF117/DF122: treat MaxLivePercent (about 60-75 for keep-last histories) as the tier and
compaction knob; do not spend a DF on lifetime-ordered carries unless the cost model changes (for example, per-request
remote GET costs that reward whole-pack death).

## Results (lab runs drive the real engine; byte-hours from file allocation, deaths and frees tracked per record)

| family (held-out) | candidate bh | dev writes | vs frontier | pass CPU | oracle gap closed |
|---|---|---|---|---|---|
| h-requests (psf/requests, 6045 versions, 824 weeks) | 0.905x | 1.194x | 1.024x | 1.35x | 0.77 |
| h-flask (pallets/flask, 7404 versions, 864 weeks) | 0.885x | 1.124x | 1.072x | 1.30x | 0.64 |
| h-zipf (synthetic, shifted skew, snapshot, delete burst) | 0.886x | 1.205x | 1.041x | 1.75x | 0.64 |
| h-co2 (owid co2 dataset, 27 x 15 MB overwrites) | 1.000x | 0.999x | 1.000x | 1.02x | none |

Frozen hypotheses: H1 (bh <= 0.95x at writes <= 1.05x) fails; H2 (below the frontier) fails on all four; H3 (closes
>= 50% of the oracle gap) passes; H4 (amp <= 1.10x) fails narrowly on flask and zipf (1.11x, 1.21x; A/A noise on amp is
about 10%); H5 (CPU <= 1.5x) passes on software, fails on zipf; H6 is mixed (age/SepBIT-style and DF101 curhist classes
are 1.06-1.20x the frontier against the candidate's 1.02-1.07x, but on flask age-based classes reach lower
byte-hours at higher writes, so the literal rule fails there); H7 passes (a backlog converges online at the offline repack's writes, 6.12 vs
6.12 MB, end size within 0.3%).

Interleaved A/B on h-requests (3 rounds ABBA, raw/ab): byte-hours 0.915x (A/A spread 2.3%), device writes 1.187x
(1.4%), pass CPU 1.36x (10%). The lab prediction (retain arm) and the native engine agree in direction everywhere;
the native prototype sees less history (only retained rows) and is 1-4% worse than the lab model.

Dev picture (pre-freeze, d-express, d-nyt, d-zipf): on express the candidate was 9% below the frontier, which did not
generalize; on d-zipf it was dominated; on d-nyt (1 MB live set) the 1 MiB guard makes it a no-op.

## Cost map

- Where pass CPU goes (raw/prof, express arrival, share of process CPU): passes 20%, of which mark 7%, carry 7%,
  quiet seal 4%, selection 4%. A root observer on the mark (as the first
  prototype and `Placement` do) disables the DF49 live-graph delta mark and forces a full scan: mark CPU 3.0 s ->
  10.8 s on express. The candidate therefore classifies with its own read-only root walk, only in passes that carry.
- Unguarded class splits multiply packs (oracle: 7x packs written, 1.9-2.3x device writes); the guard is essential.
- Fresh vs backlog (c-express, c-zipf, c-requests): online convergence and offline repack write the same bytes and
  end at the same layout; offline exclusivity buys nothing in cost here, only the lifetime of the backlog's bytes.
- Locality: git histories are single-chunk objects (runs per object 1.0); on d-nyt lifetime grouping improved
  current-object locality (files per object 3.97 -> 2.99, unguarded), the one locality gain seen.

## Literature read (full text unless stated)

LFS (Rosenblum and Ousterhout, cost-benefit and age sort); SepBIT (Wang et al., arXiv 2104.12425, sections 2-3);
Cumulus (Vrable et al., TOS 2009: utilization threshold about 0.6 for resources, 0.4 for S3 cost, lifetime grouping
proposed but not built); MFDedup (summary page and code only, USENIX PDF blocked); sliding look-back (Cao et al.,
FAST'19: primary unreachable, blocked by the proxy); perf-book c880e39 chapters 2-1, 2-4, 8-2. The F40 result
matches Cumulus and SepBIT's caveat: segregation pays only with strong lifetime skew, and threshold tuning
captures most of the gain.

## Limitations

Byte-hours count local allocation only (no remote tier prices). Lab time is simulated; quiet-seal decisions follow
real mtimes, giving about 2.5% run-to-run byte-hour noise. Kill tests were at 3 random points, not targeted at a
carry. h-co2 has only 27 versions. One host. Post-freeze work (pf-* runs, oracle with guard, combos with
MaxLivePercent, the CPU fix test file, frontier.py printing the pf arms) is labeled and did not change scoring.

## Tests run (changed paths only)

`go test -run TestF40 -count=1 .` and with `-race` on the pin plus the patch: TestF40SplitLifeClasses,
TestF40LifetimeObserve, TestF40LifetimePass (history, snapshot, delete, prune, reopen, deep verify). Every lab run
ends with an exact read of every current and retained historical version plus `Verify(true)`. raw/crash-oldbinary.txt:
kill -9 at 6/13/21 s and a full candidate run, each deep-verified OK by the pin binary and the candidate binary.

Reproduce: code/build.sh TREE OUT [native]; code/fetch40.py; code/queue.sh "family arm tag [ENV]"; code/score40.py;
code/frontier.py. Lab files are `.go.txt` so ordinary test discovery skips them.
