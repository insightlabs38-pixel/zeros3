# DF123/124 audit: verified evidence and scope

[395-file immutable owner](owner-df123124/README.md):
`f6020da0439d4ae0cfb017bd66b943afba88cefd` read-only, with
audit artifacts published only on `audit/dot`. Retain individual
producer stamps; compose any chosen changes in a fresh stamp.

## Verified

- [MA4764](ma4764/README.md) current unmodified baseline, 15 ordinary,
  15 race and three focused retire-all groups. Upstream's separate
  full authority check had a DF80 load flake and targeted rerun;
  this audit does not change its status or coverage.
- [MA4766](ma4766/README.md) current atomic FD marker still allows
  80 quiet idle files after an 80-reader burst with limit four.
  Test-only trim retains four, active concurrency unchanged,
  with a known hot-reopen cost. MA4772 is a clean candidate.
- [MA4768](ma4768/README.md), [MA4774](ma4774/README.md): exact signed
  wide persisted LIST allocations 3.40→3.01 MB. The conditional
  128-row route reproduces allocation, but not strong ordinary
  latency. Keep resident, legacy and small pages on stock.
- [MA4770](ma4770/README.md) exact receiver-verified SigV4 attempts:
  8 MiB with one replay hashes 16→8 MiB per call. Both reply
  paths concur. No-fault and WAN claims are out of scope.
  [MA4778](ma4778/PLAN.md) is the standalone clean candidate.

## Open, not selected

- [MA4776](ma4776/PLAN.md) and [MA4786](ma4786/PLAN.md):
  isolate submission completion, request slab and XML capacity with
  signed and durable mixed DeleteObjects cases.
- [MA4780](ma4780/PLAN.md), [MA4784](ma4784/PLAN.md), [LR1158](lr1158/README.md):
  exhausted throttle classification versus incompatibility, bounded
  Retry-After and cancellation. No production policy change.
- [MA4782](ma4782/PLAN.md): reuse only LIST's already parsed dispatch
  query, preserving malformed, duplicate and multipart precedence.

## Additional qualified experiments, held as policy choices

- [MA4780](ma4780/README.md) confirms a persistent 429/503 can send
  a full object PUT on stock, while the experimental busy handling
  retains the existing destination. True 404 and single-throttle
  recovery still work. Preserve third-party compatibility concerns.
- [MA4784](ma4784/README.md) real minimum hint waits and declined
  deadline/cap waits were exact in the local signed tests; commits
  not retried. The staged hint cap is not a production default.
- [MA4786 queue invariant](ma4786/QUEUE-INVARIANT.md) exhaustively
  tests the indivisibility premise in a finite model. The native
  clean patch and multi-submission checks remain independent.
- [MA4782 signed query results](ma4782/README.md): about five
  allocations saved per small LIST, no robust ordinary timing
  or recommendation to change auth or other handlers.
- [MA4776 results](ma4776/README.md): four 1,000-key mixed signed
  DeleteObjects calls 4.46→3.16 MB normally and 5.24→3.94 MB
  under race. Actual-delete/history correctness also passed;
  no live-journal performance claim.
- [MA4778 clean patch](ma4778/README.md): repeated body digest
  saved without reusing signatures. Ordinary/race, focused
  retire-all, exact inverse and both Linux builds are complete.
- [MA4786 clean DeleteObjects](ma4786/RESULTS.md): concurrent signed
  live deletes, replay, journal failure/panic and cut, ten
  ordinary/race groups each, three retire-all, Linux amd64/arm64
  and exact inverse. Standalone stamp, no merge.
- [MA4788 live holdout](ma4788/README.md): signed 256 live roots
  864→769 KB ordinary allocation with exact XML/reopen/history.
  Fewer allocations at both sizes; no robust live latency claim.
- [MA4772 clean descriptor cap](ma4772/README.md): ten ordinary
  and ten race groups, two focused retire-all, both Linux and
  exact inverse. Active borrowers unaffected; idle bound holds,
  but next-hot reopens remain a real tradeoff.
- [MA4790 publication-unit retention](ma4790/README.md):
  the 32-byte exact predecessor no longer pins a copied wide
  frame group; 512-key allocation reductions survived both lanes,
  elapsed did not settle. MA4794 will qualify the clean patch.
- [MA4792 compact delete digest](ma4792/README.md): trusted
  raw archive digest reused instead of hex encode/decode, 512
  live-key allocation counts 11,458→9,922 ordinary. Exact
  compact/legacy bytes, signed/reopen and race, no latency claim.
- [MA4794 clean suffix](ma4794/README.md): ten ordinary/race
  groups each, three focused retire-all, both Linux and inverse.
  Keeps the exact successor tail with no change to durability.
- [MA4798 CLI readiness](ma4798/README.md): stock logged
  listening on occupied bind or invalid TLS; candidate didn't.
  Actual ephemeral HTTP/TLS addresses gave exact signed bodies
  and clean SIGTERM. Targeted real-process witness, no broad gate.
- [MA4800 bounded restore index](ma4800/README.md): retains
  one pointer slot per lookahead member. Existing live signed
  restore exact under eight normal/race groups each, three
  retire-all, both Linux and inverse; synthetic index only result.
- [MA4804 broader readiness controls](ma4804/README.md):
  nine real-process tests in each lane against the exact MA4798
  CLI, including active PUT/GET, presign and TLS replication.
  The race harness is instrumented, the reused CLI child is not.
- [MA4802 close deadline tradeoff](ma4802/README.md): a late
  response need not extend best-effort cleanup, but cancel
  before dispatch can retain one of four session slots.
  Exact normal/race partial evidence, no default.
- [MA4806 restore record reuse](ma4806/README.md): independent
  experimental ring comparison; signed normal/race outcomes exact.
  Isolated 20,000-record setup 14.72→4.48 MB, no whole-run claim.
- [MA4810 clean guarded preparation slab](ma4810/README.md):
  small restores keep ring-only behavior, every notification stays
  fresh. Eight normal/race groups each, three focused retire-all,
  both Linux and inverse. One standalone ring+slab stamp.
- [MA4812 inventory memory/time tradeoff](ma4812/README.md):
  synthetic 150k-row retained heap 28.60→7.75 MB, but slower
  ordinary decode and more total allocation under race.
  Exact bounded/typed controls; no production or network claim.
- [MA4808 bounded native mapping](ma4808/README.md): actual
  signed native order plus refusal frontier passed normal and
  race; synthetic first refusal mapped 64 of 1M rows, not 1M.
- [MA4814 compact buffered inventory](ma4814/README.md):
  synthetic 150k ordinary allocations 135→77 MB and after-GC
  retention 28.6→9.1 MB, cheaper than both stock controls in
  3/4 wide decode timing rounds. Real owner replay is MA4816.
- [MA4816 signed compact inventory](ma4816/README.md):
  24k-row real signed inventories retain 2.71→1.33 MB in
  legacy/paged controls; combined allocation falls ~6.1 MB.
  Mixed timing, short-retry and late-error exact.
- [MA4818 clean native mapping](ma4818/README.md): bounded
  active restore map; shared fork runner preserves eager map.
  Signed fork/restore, loss and simulated cuts checked in both
  lanes, retire-all, Linux pair and exact inverse.
- [MA4820 bounded server encoding model](ma4820/README.md):
  42 MB exact response without a whole encoder buffer;
  ordinary isolated total allocation ~35 KB versus 168–294 MB.
  Race allocated less, elapsed mixed. Actual HTTP/TLS follow-up.
- [MA4822 clean wide-only inventory](ma4822/README.md): actual
  512-entry signed native restore, small-stock route and invalid
  last row match. Nine ordinary/race, three retire-all,
  both Linux and exact inverse. Transport remains unchanged.
- [MA4824 signed bounded encoding](ma4824/README.md):
  24k-row 6.29 MB responses exact, combined ordinary allocation
  76.89→37.38 MB legacy and 86.85→47.33 MB paged; race allocation
  wins persisted, elapsed mixed. Clean MA4828 separately queued.
- [MA4828 clean wide show writer](ma4828/README.md): identical
  signed body and bounded write shape, real early-close/TLS/H2,
  eight normal/race, three retire-all, both Linux and inverse.
  Does not change descriptor or portable hash validation.
- [MA4826 portable-frame identity](ma4826/README.md):
  isolated plain SHA/CRC exact, 19.74 MB→34 KB but slower;
  sparse/dense escape cases explain different tradeoffs.
  MA4830 prices exact length counting before any engine change.
- [MA4830 exact portable length/certified fields](ma4830/README.md):
  replacing double escaped allocation and re-scanning existing
  validated ID/digest pairs improved isolated ordinary cost.
  Exact codec parity, no actual engine/HTTP claim yet.
- [MA4832 signed paged views](ma4832/RESULT.md): bounded portable SHA
  saves 6.77 MB on a 24k-row view; exact portable frames and restore
  witnesses remain. No reliable latency improvement, no default.
- [MA4834 exact Content-Length](ma4834/RESULT.md): a second scan buys
  8.39 MB less allocation at 6.29 MB wire in ordinary and
  race; timing was inconclusive. [LR1170](lr1170/README.md) isolates
  the reader geometry and lists the primary literature.
- [MA4836 verified row replay](ma4836/RESULT.md): removes the sizing
  prepass and typed row re-encoding for wide paged only; exact signed
  bodies, 47.32→38.90 MB ordinary, 2/3 ordinary and 3/3 race paired
  wins. Not additive with MA4832. [HTTP/2 holdout](ma4842/PLAN.md)
  broadens keys, concurrency, and CPU measurement before selection.
- [MA4838 bounded row capacity](ma4838/PLAN.md) and
  [MA4840 catalog scratch](ma4840/PLAN.md) are independent queued
  allocation experiments. Neither assumes declarations authenticate data.
- [MA4838 bounded row capacity](ma4838/RESULT.md): 24k paged allocations
  minus 7.87 MB, exact portable and signed bytes, exact count refusal;
  elapsed was inconclusive against legacy placebo. [MA4844](ma4844/PLAN.md)
  prices incomplete-tree growth before promotion.
- [MA4840 warm catalog scratch](ma4840/RESULT.md): 96 warm paged entries
  allocate 32.6→0.6 MB; 18/18 both-control timing wins across three
  layouts and both lanes. No cold or retained-memory claim. [MA4846](ma4846/PLAN.md)
  is the separately scoped standalone qualification.

- [MA4858 qualified root sizing](ma4858/README.md) preserves memory
  savings with checked root hints. Boundary, early bad count, late
  missing leaf, signed portable bytes, race/authority and both Linux.
  No general latency claim. [MA4868](ma4868/PLAN.md) touches the same
  walker; reconcile rather than stacking producer stamps.
- [MA4866 qualified v1 describe](ma4866/README.md) sets an already
  known length for large object descriptors only. [MA4860](ma4860/RESULT.md)
  measured ~1.05 MB less allocation for 762,296 reply bytes. HTTP/1+2,
  exact inverse and Linux both passed; latency not established.
- [MA4862](ma4862/RESULT.md) mixed early admission passed; late sharing
  intentionally forgoes some allocation savings. Catalog-only clean
  [MA4868](ma4868/PLAN.md), typed slice [MA4864](ma4864/PLAN.md), and
  compact streaming [MA4870](ma4870/PLAN.md) remain queued experiments.
