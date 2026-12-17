# DF103: test reliability and qualification runtime recovery

Baseline research/next 398d6efa (DF101_COMPLETE, DF102_COMPLETE, DF101_DF102_INTEGRATED). Qualified tree d2829c31.
Authority membership, strict semantics and cadence are unchanged. Evidence: raw/ (repairs.txt, perf.txt, qualification.txt);
reproductions in code/.

**Test repairs** (mechanism, old-premise proof and sensitivity in raw/repairs.txt):
- DF92LooseInventoryConcurrentPublish had no synchronization, so it passed or failed on timing. It failed 5/20 under load
  on the base binary. Three writers now publish while each scheduled pass is held at its mark until new publications
  land. A pass runs only once dead chunks, found independently in the files on disk, exist. The test then asserts each
  of those chunks is a walk candidate and is reclaimed. Every failure path shuts the writers down. Results: 0/20 under
  load; a mutation that loses records fails 3/3; race build passes.
- DF100PagedPublishWriters damaged a page that only the first tree held, so the publication sometimes legitimately
  succeeded (2 of ~45 pages; observed 11/240). It now damages a page in the intersection of both trees' page sets, with
  the premises asserted. The DF100PagedPublishCut hook ran on concurrent page writers with a plain counter; it is now
  atomic (fixed on inspection, because the child's os.Exit hides detector reports).
- BulkReplicate_ThroughStandardReverseProxy: a go1.27 net/http race. The server closes the unread request body on the
  first response write, and the transport's final body read then closes the backend connection mid-response. A forced
  reproduction gives the exact lane signature. The test proxy now enables full duplex; the assertions are unchanged.
- FB10JournalCursor: a constant 0xa5 stale fill made the "torn" journal byte-identical to the intact one in 1 run of
  256. The fill is now byte^0xa5, with the premise asserted. Results: old fill failed in a bounded search; new fill
  passes 200x22. FB03 and B4InFlight were already fixed in DF79 and have no lane failure since; not reopened.

**Engine defect (zeros3.go, authDeltaBody.prefetchFrames).** The prefetch scan walked every frame of the window on
every read, so its cost grew quadratically. On the retire-all path, a StreamingGet profile put 97% of CPU in that scan's
map lookups (1.6e9 frame visits, 0 prefetchable LZRC frames). It now visits only the indexed prefetchable frames
(dictionary-free LZRC) in [lo,hi]. Decoded bytes and verification are unchanged. Retire-all CPU-s alone (raw/perf.txt
section 4): StreamingGet_Matrix 242->4.5, DF19YieldExactConcurrent 655->22, DF42PrimedAndResidualFrames 157->14,
DF16NativePrimedLifecycle 165->12, DF16TransferTierRepair 76->4.9, DF29LZRCFrameLifecycle 43->4.3,
PackCompression_RepackMatrix 24->1.5. Implicated native suites: 58 pass, 20 env skips. The source map and
rgProducerSource were regenerated; producer sums are unchanged.

**Why DF101 took twice as long.** The same-host A/B of base 5e63f63e against the DF101/DF102 tree (ABBA, 11 tests)
was equal within ~5%. Runner, validate.sh and costs were identical, and utilization was 96-97% in both lanes. DF101's
authority lane used 9737 CPU-s against DF99's 4826 for the same work (per-test median ratio 1.99). The extra cost is
host throughput, not code: this host measured one binary's DF40SealWriteFault at 51 and 33 CPU-s in two windows. The
long tails of both lanes were StreamingGet_Matrix and DF19YieldExactConcurrent, the tests the prefetch defect inflated
under retire-all. Oversubscription (GOMAXPROCS 4 per process at 4 jobs) costs ~7%; GOMAXPROCS is left unchanged
because changing it would alter the concurrency the tests exercise.

**Runner and fast costs.** 262 tests had no recorded cost: they ran as 4 s each, and 9.85% of the selection was
unknown, near t1run's 10% refusal. t1run gained -add-costs. It measures only tests missing from the cost file, adds
them atomically, records provenance in the sidecar, and refuses to run on failures, an incomplete run, authority or race
modes, or -update-costs (q1_test). The 262 were measured once (227 pass, 35 skip), and no existing entry changed. 51 of
them cost over 1 s and leave the fast selection under its recorded-cost contract (239.8 s); 211 stay in it. The fast
lane now has 0 unknown tests.

**Final qualification** (fresh log dir, T1_FRESH=1, once each, same test binary ffa4da09; raw/qualification.txt):
- fast: PASS 81 s; 2287 selected, 1995 pass, 292 skip, 0 failing; 75.0 s wall, 239 CPU-s. Both maps PASS.
- authority: PASS 819 s. Retire-all: 2540 selected, 2258 pass, 282 skip, 0 failing, 0 unexpected skips; 761.9 s wall,
  2832 CPU-s. Native: 120 selected, 109 pass, 11 skip; 56.2 s. Membership is the same as DF101 (2540 + 120 of 2660).
- Compared with DF101 (344.9 s fast, 2503 s + 115 s authority on a slower host window), these numbers mix the fixes with
  host variation; only the same-host measurements in raw/perf.txt attribute a speedup.

Not done: no repeat campaigns, authority-race, full root, cost refresh or GOMAXPROCS change. Future research: IDEAS.md.
