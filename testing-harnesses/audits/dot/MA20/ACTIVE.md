# MA20 active checkpoint

Historical checkpoint. See [completed results](README.md) for selected variants and qualification.
Reviewed DF32 lines 38101–40166 through memory-prefetch, persistent verified cache, pack overlay, authenticated span index, offload/bundle staging and collection controls. Eight independent draft alternatives are preserved in active/, with mechanical test-accessor adjustments where a private in-memory representation changes. Qualification and measurements are pending.

All intended experiments use local exact byte and state checks. No changes to object creation/retirement authority, no real remote deletion, no format or wire changes, and no Duet defect reproduction.
