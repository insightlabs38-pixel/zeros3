# F43 frozen specification (committed before any held-out or scored run)

Engine pin research/next aad58753e + F42's `f42-gensrc.patch`; F43 lab code is `patches/f43-genresid.patch`
(over the F42 patch) and `code/zeros3_f43lab_test.go.txt` (build tags `f42lab,f43lab`). Workloads come from
`code/corpus.py` (NumPy PCG64/Philox, Python SplitMix64, Python MT19937 `randbytes`, NumPy arange/struct; real
zeros3.go revisions, LibreOffice PCM16, gzip). Dev split: seed 4301 (exploration, unscored). Held-out split: seed
4302, generated only after this file is committed; its parameters (Philox/SplitMix streams, densities 30/3000/
300000/2e6, 16 KiB clusters, 50% cover, 200 indels, a 300 KB authentic interval, f32 edits and all-ulp shift, MT
6 MiB) differ from dev.

## Arms (each version of a workload under its own key; 4 online maintenance passes, then offline compaction)

- cdc: PUT only. opt / opt-arch: PUT + AuthorityOptimize (serve policy, profile mixed / archive).
- gen: PUT + `labGenResid` per version over the producer's declared recipes, engine matcher, default (cold) framing.
- gen-hot: same, tier hot (no LZRC frames). gen-decl: same as gen with producer-declared extents.
- gen+opt: gen, then AuthorityOptimize. A version equal to one recipe's stream is adopted whole (F42 path).
- Admission (all gen arms): publish only when envelope + new base bytes <= 0.90 x the object's ordinary
  compressed price (`packPriceLen` over 1 MiB pieces) and at least one copy from a base exists.
- Control/authentic workloads (no recipe): cdc, opt, opt-arch only.

## Hypotheses and scoring (held-out)

- H1 storage: for every held-out generated workload with at most 25% of its bytes changed, the gen arm's final
  allocation above the empty-store floor is <= 10% of the cdc arm's. Pass = all such workloads.
- H2 attribution: on the paired history (generated base vs os.urandom base, identical edit program), opt-arm
  allocations differ by <= 2% (ordinary delta reuse is not caused by generation); the gen arm's saving over opt
  is >= 90% of the base stream's size.
- H3 admission safety: every workload where gen is not admitted keeps its cdc allocation (+/- 1 pack page);
  no gen arm ends above cdc + 64 KiB on any workload.
- H4 correctness: every stored version reads byte-exact (whole and ranges, every arm, across reopen) and every
  store passes verify -deep; every invalid descriptor in TestF43Create is refused with nothing visible and the
  floor restored after settle; corruption of an envelope fails closed (no wrong bytes).
- H5 residual form: on held-out sparse workloads, the XD envelope (gen-decl blob) is within 2.0x of the best
  standalone sparse patch (`code/residfmt.py`, patchx deflate/xz), i.e. a new residual descriptor is not
  justified by size. Fails if any >2.0x where the patch is >= 4 KiB.
- H6 reads: for counter-based generators (PCG64, Philox, SplitMix), median 4 KiB first-touch range on the gen
  arm <= 4x cdc, and 8-way concurrent whole-read throughput >= 300 MB/s. MT19937 is expected to fail (forward-only
  generation) and is reported, not scored.
- H7 creation: direct creation from a descriptor writes <= 2% of the object's bytes to the store before
  maintenance (peak allocation above floor), with final allocation equal to upload+adopt within 8 KiB.

Measurements reported but not scored: CPU of each step, whole-read throughput, repeated/neighbouring ranges,
interrupted publication residue, bundle size, plan-cache bytes, A/A spread. Reads interleave arms with a
second cdc store (A/A). Changes after this commit are labelled post-freeze in README.
