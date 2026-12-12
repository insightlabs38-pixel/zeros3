# MA2358: whole-record prefetch should not open a partial-read index

Source inspection on pinned DF82/83: `prefetchRemote` calls `remoteSpanRange` before its Boolean condition tests whether the request covers only part of the chunk. For a whole record it throws away the result and always chooses the existing header+payload fetch. In the stock engine, computing the discarded result may load a local sidecar and parse its authenticated block table.

Test one change only: check partial coverage before entering the sidecar path. Existing partial-span and whole header+payload planning, validation, digest checks and returned bytes must stay exact. A/A stock, bounded benchmark client, cold and warm repeated and rotated 4 KiB plus whole signed lanes with exact response bodies; report index-cache slots, remote bytes and CPU separately. Qualification and results are pending. This is independent of the MA2356 scratch experiment.
