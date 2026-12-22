# Ideas beyond DF139
1. Let the rewrite rule of raw packs (25% gain, DF72) weigh bytes against the pack's read rate: numeric data at 0.80 of its size stays raw for good today.
2. Rows of mixed fields (lidar points, vertex buffers, database pages): find the row length, then fields by width and predictor, as OpenZL does with a schema.
3. Decoded numbers of a container's compressed members: canonical streams (B8, splice) already hold decoded bytes, and would take numeric records unchanged.
