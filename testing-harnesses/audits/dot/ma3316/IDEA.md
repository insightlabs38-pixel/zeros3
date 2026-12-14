# Follow-up: stream the DF100 prune frame materialization

DF100 already avoids a large reopen replay after prune but the
apply path stages all JSON frames and parses each one again.
Investigate a common one-frame visitor behind buildPruneFrames
and applyHistoryPrune. It must keep identical grouping, exact
journal bytes and crash recovery. Prevalidation and error timing
need explicit proof: Go JSON normalizes malformed UTF-8 and the
current parser enforces payload shape/limits. Do not substitute
typed rows for the decoded wire form unless the same checks and
rare-input fallback preserve behavior. No patch or result yet.
