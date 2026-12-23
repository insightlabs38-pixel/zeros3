# 149: Reuse private plan-cache inflater state

DF24/DF28/DF96 handoff: cache CPU/heap cost; complement existing native pooled writer. Exact owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Pool private DEFLATE reader and its resettable bytes.Reader. Each read resets a new stream, retains the existing output limit and entry validity checks, closes reader, and detaches the input before return to pool. Returned decoded bytes are independent allocations, never shared with the pool. Both grouped small-entry and separate file get paths use the helper. No cache format or compression level change.

Actual native graph-layout payloads from historical Go source and ELF ZW2/ZW3/ZW3r 4 MiB envelopes (exact complete target roundtrip; full layout and short genuine-span prefixes), persisted through actual rgPlanCache.put/flushSmall then read using fresh cache object from grouped segments and separate files. Six actual entries in each tier. Four x 400 exact get operations in each tier plus four concurrent readers ×80 operations.

| Entry lane | Median legacy ns | Candidate ns | Legacy B/op | Candidate B/op | Allocations legacy→candidate |
|---|---:|---:|---:|---:|---:|
| small | 27,546 | 4,772 | 41,272 | 744 | 10→5 |
| large | 796,058 | 804,633 | 343,220 | 303,392 | 93→88 |

Small median ~5.8× faster and 98.2% lower total allocation. Large retains wall performance at this scale and reduces total allocation 11.6%. These are actual cache get leaf operations, not overall optimizer speed. Concurrent exact outputs all matched. Native three-version source store: real hot planner no-cache/cold/warm planned result identical, warm option hits=6, feature/option misses=0, corruption=0; deep store verify. Reset after ordinary interrupted compressed stream also tested in final candidate, next valid stream byte identity preserved. Initial fixture build error (test-only wrapper not available in single-file build) retained; corrected to native ingest/commit.

Reproduce with Go 1.27, exact owner and independent native patch, code files here. Set ZEROS3_LZRC131_ROOT to historical inputs matching source.sha256; `go test zeros3.go zeros3_backlog_layout143_test.go zeros3_backlog_heat93_test.go zeros3_backlog_plan149_test.go zeros3_backlog_plan149_reset_test.go -run '^TestBacklogPlan149(Native|Reset)?$' -v`. Stock timing omits reset-only test and patch. Final qualification and replay receipts below. No cumulative work.

Final accepted independently. Exact owner producer identity regenerated and checked. Ordinary and strict-retire native cache panels (including unchanged exact warm optimizer plan and interrupted-stream reset) pass; race run passes all three targeted tests, including concurrent actual cache reads. Exact replay matches tested candidate blob in raw/patch-replay.txt. Full campaign gate not run.
