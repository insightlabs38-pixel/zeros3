# DF15 · Joint deduplication and compression granularity

## Decision

No tested segmentation or selective-reuse architecture improves the
native physical frontier enough to integrate. The fine-grained penalty is
mainly DEFLATE window loss at independent record starts. Boundary choice
cannot recover it at a fixed record count. Reuse in authentic histories is
mostly in matches of about 115–140 B, far below the break-even size of a
separately stored record. Exact coordinated segmentation beat CDC and
independent boundaries on source-member histories, yet native delta
remained smaller on every authentic instance. The best DF15 lever was the
granularity of delta's own compressed domain. Program-budget frames
gained up to 4.3% in development but failed the frozen confirmation
rule. The engine is unchanged from DF14; the rule is preserved as
`framing.patch` with tag-gated tests.

## Where fine-grained compression goes

First version of each family, DEFLATE payload bytes. "With history"
keeps each fragment's preceding 32 KiB as the stream dictionary.

| Fragments | One stream | With history | Independent records |
| --- | ---: | ---: | ---: |
| MDN, native CDC (60) | 699,555 | 700,425 | 728,717 |
| MDN, 1 KiB CDC (17,778) | 699,555 | 887,148 | 5,344,841 |
| M4 tar, 1 KiB CDC (7,109) | 2,032,776 | 2,219,273 | 3,634,662 |
| BusyBox, 1 KiB CDC (1,682) | 1,058,786 | 1,128,688 | 1,325,106 |

With their history, 1 KiB MDN fragments cost 27% more than one stream.
Independently they cost 664% more. Groups of 16 and a generous pack
dictionary recover only part of this. Native XD needs 204,910 and
158,050 ops for the two MDN deltas. Copies average about 115 B, and few
exceed 4 KiB. Even with ideal history context, 1 KiB deduplication keeps
2,508,247 B of MDN payload, against 1,602,049 B for the XD chain.
A record shared three times breaks even only above about 102ρ bytes, so
about 1.9 KiB on MDN and 490 B on M4 tar. [Audit](AUDIT.md) ·
[Method](METHOD.md)

## Bounded exact oracle

Catalogs combine CDC at five scales, landmarks, format boundaries and
verified match edges. They add coarse anchor intervals and short fine
intervals, each priced by its actual native record cost. HiGHS solved
the joint MILP to proven optimality on 11 authentic and 10 synthetic
instances. The solver agreed with exhaustive enumeration on 300 random
catalogs. A twelfth, M4 `tests/Makefile.in` with 794,447 edges, reached the
30-minute limits of both the LP and the MILP with no incumbent. Its
independent DP cost 185,120 B against 191,560 for CDC and 134,043 for
the XD chain (`raw/oracle-unsolved.jsonl`; non-finite fields are JSON
`Infinity`). Natively placed allocation, all versions visible:

| Three-version history | CDC | Best independent | Exact joint | Native delta |
| --- | ---: | ---: | ---: | ---: |
| M4 `m4.texi` | 294,912 | 299,008 | 151,552 | 126,976 |
| M4 `m4.info-1` | 319,488 | 315,392 | 290,816 | 155,648 |
| M4 `texinfo.tex` | 385,024 | 380,928 | 339,968 | 188,416 |
| BusyBox window | 294,912 | 294,912 | 290,816 | 212,992 |
| MDN window 1 | 57,344 | 61,440 | 61,440 | 53,248 |
| MDN window 2 | 69,632 | 73,728 | 73,728 | 53,248 |

Coordination matters: the joint optimum reached 9–49% below CDC on the
M4 members. It still stayed 19–87% above native delta. The optimal
segmentation of the MDN windows has 6–8 records and gains only 0.5–0.6%
over independent boundaries in the priced surrogate. Joint segmentation beat native multi-base delta
only on the synthetic case where six objects each share six of twelve
random blocks: 430,080 against 495,616 B. It tied on conflicting and
reordered boundaries and lost on dense edits and partial sharing. Exact
segmentations retain more after expiry than CDC because shared records
stay live.

## Boundaries, model and selective reuse

- Snapping native CDC boundaries within ±T/4 to the best content-defined
  candidate saved 0.2–0.4% at native scale and 1.1–1.35% at 16 KiB.
  These figures use an exact chain DP. The full-history bound for those
  cuts is 0.9–15%. The O(n) crossing-match model reached 52–88% of the
  exact gain with Spearman 0.35–0.79 across families, and no compression
  calls.
- Compressing each delta literal run with its reconstructed context
  costs 1.2–3.4× the native envelope on MDN, M4 tar and BusyBox. Absorbing short copies also loses,
  as does DEFLATE patch-from with an aligned base window. Separate
  streams lose the context literals share with each other.
- At 4 KiB granularity the newest version's copies touch 97–100% of the
  base records on MDN, M4 tar and BusyBox. Referencing record subranges
  cannot free retained base storage on these histories.
- XD frames close every 128 KiB of target, so a frame's program averages
  12–20 KiB on MDN and rarely fills the 32 KiB window. Frames are
  independent streams, so an exact frame DP is valid. At similar mean
  inflate per point read it beat uniform rules by 0.7–2.4%.

## Frozen native confirmation

Seven previously unused families were fetched twice. The second pass
reversed family and lane order. 143 of 147 allocation states matched;
four pythia states differed by one 4 KiB block.
Visible allocation, acquisition A:

| Family | CDC | Native delta | Delta, 512 KiB span | Program 64 KiB |
| --- | ---: | ---: | ---: | ---: |
| emoji JSON | 327,680 | 196,608 | 196,608 | 196,608 |
| grep tar | 8,572,928 | 3,239,936 | 3,207,168 | 3,190,784 |
| emoji SQLite | 446,464 | 299,008 | 303,104 | 303,104 |
| libsqlite3, RFCs, Pythia, grep xz | | = CDC | = CDC | = CDC |

Program frames saved 1.5% on grep tar and lost one block (+1.4%) on the
emoji database. They tied on the other five families. Warm 4 KiB reads
on emoji JSON rose from 0.46–0.63 to 2.54–2.59 ms, because each object
became one frame under the 4 MiB span cap. The rule required ≥2% on two
families, no loss above 1% and reads within 2×; all three failed. In
development the same rule gave MDN −4.3% and M4 tar −1.8%. Replanning
after expiry turned both survivors into CDC, which removed any lifecycle
difference. The `merge256` lane joins CDC chunks up to the 256 KiB pack
limit. It ranged from −1.2% to +3.0% against CDC. [Protocol](FROZEN.md) ·
[Summary](raw/summary.tsv)

## Handoff to DF16

Most of the remaining gap needs shared context, not segmentation.
Long-window LZMA bounds the opportunity on the development histories.
Each later version, conditioned on all earlier ones, cost 213,571 and
175,749 B on MDN. XD costs 467,064 and 406,268 B. On M4 tar the figures
are 666,921 and 591,612 B against 1,467,771 and 1,293,344 B. LZMA alone
is 1.25–1.67× smaller than DEFLATE, so cross-version context is worth
about 1.3–1.5× beyond codec strength (1.16× on BusyBox). Within DEFLATE, a 32 KiB
base-aligned dictionary per frame saved 0.7–3.7% of the delta. Added to
program frames it brought MDN to −11.2% and −14.9% before placement. The
record-level analogue failed: a pack dictionary costs more than it saves
at native chunk sizes. DF16 should price context that spans records,
including base-window dictionaries for delta frames. It should keep the
frame read cost bounded.

## Completion matrix

| Question | Status | Evidence |
| --- | --- | --- |
| 1. Recoverable fragmentation penalty | Completed, negative | Window loss dominates; fixed-count placement recovers ≤1.35%; exact catalogs remain ≥15% above delta on authentic histories. |
| 2. Compression-aware boundaries | Completed, negative for native adoption | Record snapping ≤1.35%; frame DP and program frames positive in development, rejected by frozen confirmation. |
| 3. Coordinated versus independent segmentation | Completed, positive within bounded catalogs | Joint MILP 9–49% below CDC and up to 49% below independent DP; no scalable native planner built. |
| 4. Selective reuse preserving compression domains | Completed, negative | Context literals, absorption, patch-from and record-granular retention all lose or save nothing. |
| 5. Competition with native delta | Completed, negative | Delta smaller on every authentic instance; segmentation wins only a synthetic many-object sharing case. |

Partially investigated: the joint oracle was not scaled beyond 256 KiB
windows and 0.5 MiB members, or into the native planner. Its catalog
construction took about four minutes per MDN window. Program frames
with a smaller span cap could remove the small-object read penalty.
That variant is untested and unconfirmed.

## Qualification

The research harness builds and its unit tests pass on the DF14 engine.
With `framing.patch` applied, the frame tests and C12 fast re-encoding
passed under the race detector. A 120 s fuzz run executed 33,727 inputs,
400 corruption trials passed, and the affected authority, delta and
planner suite passed in 320 s. After the reversion `zeros3.go` matches
DF14 byte for byte. Without fixtures, `go test -run TestDF15` passes two
tests and skips the eleven fixture-dependent ones, which ran separately.
[Reproduction](REPRODUCE.md) · [Evidence](raw/)
