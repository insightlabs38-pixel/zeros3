# MA396: Give delta preparation the suffix the publisher already has

The optimizer publisher already knows the selected node's position in its sorted changed-node list. Pass that exact suffix to the parallel preparation stage rather than searching the entire list for the same node again. Selection, ordering, worker and byte budgets, retained preparation work, and publication checks remain as before.

At 32,768 nodes, the isolated position lookup costs 313.3 ms when requested for every row, or 19.0 ms at one lookup per 16, versus below 0.03 ms with the inherited positions. That just measures repeated lookups, not end-to-end optimizer speed. The existing native DF32 parallel-apply equality and cancellation tests passed on the ablation. No full production rollout or producer-table audit for this separate patch.

Apply after MA382 in a scoped checkout, then run the scoped test and TestDF32ParallelApplyExact/TestDF32ParallelCancel. This patch modifies a separate part of the optimizer transition from MA394's report annotation; qualify both together if integrating.
