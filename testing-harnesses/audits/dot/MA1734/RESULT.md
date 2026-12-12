# MA1734 | Qualify compact remote read-index decoding and cache accounting

Apply the complete patch with patch --fuzz=0 -p1 to DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416. It contains the engine delta and the corresponding accessor updates in existing DF23 tests; their inputs and assertions are unchanged. The engine retains the encoded table plus a small offsets array instead of expanding an object per entry. Cache accounting includes both retained buffers. No serialized shape, check, eviction ordering or singleton-budget exception changes.

The actual index cache retains the expected item and evicts by the charged capacity; all exact lookup and signed native remote controls passed. Five focused tests, four race checks including healthy remote spans, cold codec and recall/collect; Linux amd64 and arm64 builds. Both source files apply exactly with zero patch fuzz; unchanged producer checksum table.

[MA1732](../MA1732/) found 75% less parser allocation and 26% less estimated retained buffer size on the dense native fixture. This is independent of MA1733's one-pass builder and not an end-to-end latency estimate.
