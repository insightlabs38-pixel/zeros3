# MA64-03: exact fixed delta-shell metadata price

Owner comparison: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF135); engine 09f279f0e8ef237400e423185b922abaf96ff9e2. Independent experiment, not a cumulative patch.

The planner prices a fixed-shape delta metadata record by building and checksumming a temporary encoded record. The candidate counts the exact bytes, including the current varint widths, fixed sketch, fields, and checksum length. Real serialization and persisted checksum verification remain untouched. This is a planner-only cost model, not a record decoder.

## Evidence

- The exact native price was matched under raw, loose and grouped rounding over actual 4 KiB source CAS pieces, 1–4,096 logical pieces per shell, including repeated identities. Every ordered piece and component cardinality matched, as did write accounting.
- The direct marshal oracle checks all 12 size classes, five base counts and seven piece-count boundaries, including multi-byte varints. Stock and candidate both reject invalid size and excess bases; the candidate also checks the existing piece bound.
- 4,096 pieces: stock 1,198,952 bytes allocated/call, candidate 513,192 (57.2% less). One piece: 1,488 → 464 bytes. Timing is mixed.
- Actual four-revision source workload: all 16 separate processes returned exactly identical plan SHA, options, chosen bases, objective/physical quantities, and native record digests after apply. Whole reads and deep verification matched.
- In the two-thread runs, median planner CPU 1,139 → 1,647 ms, with a wide spread and competing image archival activity during the first samples. The subsequent single-thread ABBA, BAAB repetition gave 1,485 → 1,432 ms, with a reversal across halves. No robust end-to-end acceleration is established.

## Disposition

Held. A substantial isolated allocation reduction is real, but the duplicated wire-layout pricing logic and noisy/regressing native planning timings do not justify promotion yet. If revisited, share an authoritative encoded-length model with the serializer without modifying its verification semantics, then measure actual high-piece-count optimization workloads under isolated conditions. The experiment and complete successful receipts are preserved, not applied to the engine.

## Replay

Place the common test in the DF135 engine directory. Use the four pinned historical ZeroS3 source files from the earlier wholetrace47 corpus (see its acquisition record) with ZEROS3_DELTA102_ROOT pointing at their parent workspace. Build and run with Go 1.27:
`go test -c zeros3.go zeros3_backlog_delta102_test.go -o stock.test`.
In a separate checkout apply changes.patch and add the candidate-only size oracle before building. Run TestBacklogDelta102Shell, TestBacklogDelta102Plan and, in the candidate, TestBacklogDelta102Size. Raw receipts record individual runs; do not compare timings across resource-constrained machines as if controlled.
