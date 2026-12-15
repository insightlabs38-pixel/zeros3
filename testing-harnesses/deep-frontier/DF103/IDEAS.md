# DF103 ideas (future research only)

- Served delta reads re-read and re-hash whole pieces per decoded frame. Under retire-all,
  TestP2_RangeReadsMatchReferenceOnEveryLayout spends ~33% of CPU in authCtx.readPiece -> casRead and ~18% in SHA-256
  (raw/perf.txt section 6). A verified-piece cache scoped to one authDeltaBody, or frame-granular reads, could cut
  ranged-read amplification. This is an engine design question with integrity implications, not a test fix.
- Replicate does not retry a bulk fetch that an intermediary truncates when it closes an unread request body
  (raw/repairs.txt, bulk proxy). The test now uses a full-duplex proxy; whether replicate should resume such a fetch
  on its own is an open product question.
- Authority lane costs are recorded in normal mode only. Retire-all inflates some tests far beyond their normal cost,
  and the lane schedules them as if they were cheap. A measured retire-all cost column would need its own full refresh,
  which was outside DF103.
