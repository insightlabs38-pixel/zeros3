# Authority record-group audit

All artifacts use the exact DF89/DF90 owner base unless noted.
These are independent patches and studies, not a merged AG bundle.

- [MA2748](ma2748/README.md) is a sealed append-buffer patch.
  [MA2744](ma2744/README.md) found allocation reductions from
  2.24 MB to 0.327 MB and 14.02 MB to 1.70 MB on native append
  fixtures, with identical group files and reopen results.
- [MA2749](ma2749/README.md) is the sealed compaction scratch patch.
  [MA2745](ma2745/README.md) allocation fell 66% on sparse and 30%
  on denser victims, all 12 identical. Heap delta was sampled
  just before append, not whole-process peak.
- [MA2750](ma2750/README.md) confirmed unnecessary rewriting
  at the default 1 MiB size: 15.7 MB copied across three all-live
  passes at stock versus zero with the full-group guard. Growth
  regrouping and real retirement still occur with the same final
  layout and exact records; standalone qualification follows.
- [LR811](lr811/README.md) confirms that consecutive repetitions of an
  older group ID are not consumed by the tomb proof. Slice capacity
  98.3 KB→3.50 KB on key-local bursts, to 24.6 KB on stripes,
  unchanged for separated waves; exact native group bytes and reopens.
- [MA2746](ma2746/README.md) saved healthy-selection allocation
  by sorting only victims, but sorting pointers alone lost seven
  of eight sparse-history wall pairs. The exact tomb-only mark
  shortcut and sequence-ID alternative remain separate.
- [MA2747](ma2747/README.md): borrowing a truly single framed write
  saved 31% allocation on 814 singleton appends, exact files, no
  reliable elapsed win. Don't alias MA2748's owned reusable buffer.
- [MA2751](ma2751/README.md): exact fused seal bytes; 8K isolated
  allocations 2.26 MB→344 KB. Native sealing/reopen test follows.
- [MA2754](ma2754/README.md) is the sealed all-live group guard,
  including no repeated writes after reopen, growth/tomb controls,
  B9 focus/race checks and both Linux builds. Apply independently
  or wait for the MA2755 composition holdout.
- [MA2753](ma2753/README.md): sorting selected scalar IDs reduces
  the held selector but not total native sparse/dense rewrite time.
  Keep stock ordering with actual victims; test a no-victim fast path.
- [MA2756](ma2756/README.md) moved fused seals into native writes:
  exact files and 15.8% less allocation on short metadata frames,
  but mixed or worse whole timing. Not in the qualified patch set.
- [MA2755](ma2755/README.md) seals the three-patch combination.
  All 24 native replays passed whole/range checks and deep verify
  after reopen; libarchive allocated 4% less, history flat.
  No sustained timing loss on either lane; neither showed the
  deliberately targeted all-live repeat-copy pathology.
- [MA2757](ma2757/README.md) exact native inventory/regroup
  projections cut allocations without changing files. The two
  changes are separate candidates, not part of MA2755.
- [MA2761](ma2761/README.md) confirms the all-live guard on real
  64-byte objects with one-piece pins: 394,800→0 bytes copied;
  retirement still worked, with 64% less copying and identical
  final bytes. All 900 signed ranges and reopened verifies passed.
- [LR812](lr812/README.md): packing seal offsets/kinds saves
  0.97–1.42% logical group bytes and zero projected 4 KiB
  blocks on three native fixtures. No format change.
- [LR813](lr813/README.md): a copy-free reclaim ceiling was
  nonzero only for 80% clustered short-pin retirement at 4 KiB,
  not equal-death stripes. No discard mechanism selected.
- [MA2759](ma2759/README.md): bounded seal-entry preallocation
  cut reload allocations 17–22%, with exact records and tombs.
  Default-size and composability checks follow.
- [LR814](lr814/README.md): incremental suffix reads avoid repeated
  known prefixes when other handles observe active append growth.
  Native cross-handle measurement is separate (MA2763).
- [MA2763](ma2763/README.md): shared reader suffix-only refresh
  cut tail bytes from 155 MB to 18 KB in the default-target
  single-append lane, with exact group bytes/locations in all
  36 runs. This is refresh-only; standalone qualification follows.
- The MA2762 concurrency lane reused one listing across each
  64-publish burst; it found no sustained writer-tail regression.
  It is not a claim about continuous listing load.
  [MA2762](ma2762/README.md) now seals each projection separately:
  focused race checks, exact mixed/legacy controls and both builds.
- [Follow-up evidence](AG-FOLLOWUP-EVIDENCE.md) records open
  tradeoffs and ideas that are not patch recommendations.
- [MA2760](ma2760/README.md): no-victim sort skip cut healthy
  maintenance allocation, but all six dense-rewrite elapsed
  pairs were slower. Retain the existing traversal.
- [MA2764](ma2764/README.md): grouping default-size input buffers
  and sizing entries saved 21–27% allocation together. The
  individual timing controls are mixed; repeat before selecting.
- [MA2765](ma2765/README.md) seals the append suffix as an
  independent patch. It passed 288 signed requests, 96 visible
  record updates, 33 process-kill cuts and both Linux builds.
- [MA2770](ma2770/README.md) is the optional six-change overlay,
  tested together on exact libarchive/history, short-pin
  retirement, signed shared refresh, races and both Linux builds.
  Use the overlay in place of its component patches, not atop them.
- [MA2769](ma2769/README.md): 108 exact stock, combined and
  placebo replays confirmed a 21–28% grouped-reload allocation
  saving; larger controls improved beyond the placebo.
- [MA2766](ma2766/README.md): scratch reuse saved 23–30% within
  group verification, but at most 2.6% on the real whole-store
  controls. Check whole verification at realistic group widths.
- [MA2767](ma2767/README.md): per-shard sort removal and quicker
  legacy digest checks matched lists but did not hold native
  performance. Keep stock listing.
- [MA2771](ma2771/README.md) seals the reload-only allocation
  improvement separately from MA2770. It keeps the format,
  checks and per-file verification path unchanged.
- [MA2772](ma2772/README.md) established material whole-verify
  allocation savings on a real 56,832-frame history:
  about 15% shallow and 17% deep, exact across all runs.
- [MA2773](ma2773/README.md): extent and decoder reuse are
  independent; together they cut historical whole-verify
  allocation 26–31%. Smaller real whole-verify gains remain
  about 1%; decoder-only is not recommended.
- [MA2775](ma2775/README.md) seals bounded whole-verify extent
  reuse independently. Exact default-width historical report,
  signed reader, race and both Linux builds passed.
- [LR816](lr816/README.md): a CRC residue shortcut saves only
  about 0.53 ms off the history's checksum-only budget. Keep both
  production checks rather than adding another verifier path.
- [MA2776](ma2776/README.md) confirms the large-history
  combined allocation win but misses the light libarchive
  whole-verify gate. Retain MA2775 alone; repeat with placebo.
