# Ideas beyond DF162
1. **Differences across layouts.** ZN7 predicts a tensor from the same tensor of an earlier step, but only if both lie whole in one object. A woven extent
   of the earlier step is exactly the predictor a differently sharded later step needs.
2. **Element-wise layouts.** Transposed matrices (Conv1D against Linear), and fused or interleaved query, key and value blocks are patterns with runs of one element or one head. The
   format can say the latter; nothing proposes them.
3. **A saver that never writes the second copy.** A DCP storage writer could send boxes and coordinates instead of files, and the files would be synthesized.
