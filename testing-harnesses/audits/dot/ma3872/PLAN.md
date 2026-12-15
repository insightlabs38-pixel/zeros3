# MA3872: reconstruction planner sorting and co-access memory
Compare two independent planner-only changes. Compute order keys once
into contiguous numeric scratch and sort their indices rather than
rehashing two 32-byte keys for each comparison. Reuse cross-cluster
coordinate scratch and sort its in-place values because only membership
counts, not prior order, are consumed. Preserve exact ranking, ties,
duplicate requests, empty anchors, both pin modes, actual family plan,
estimated windows and replay bytes. Report real-plan and isolated
wide-family pricing separately; do not infer whole-maintenance speed.
