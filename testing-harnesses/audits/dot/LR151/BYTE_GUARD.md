# Follow-up byte-guard study (frozen before new runs)

Retain the six original arms. Add preallocated full-map reader as a
matched parser control and an adaptive checkpoint. Adaptive trigger:
after at least eight commits since the checkpoint, checkpoint when
suffix bytes reach half the current flat locator size, or at 128
commits. In steady use replay is no longer than the earlier threshold
plus one batch, subject to a changing resident size. Compare on original
histories and two new alternating small/large recording patterns:
4,096 residents (317 batches) and 8,192 residents (421 batches).
Do not treat a per-run checkpoint read advantage over the unreserved
flat parser as algorithmic unless reproduced with the matched parser.
