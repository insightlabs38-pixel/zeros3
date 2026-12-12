# MA1767: keep authority component accounting binary

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the adjacent engine patch with `patch --fuzz=0 -p1`.

In full storage stats, native pin/delta records already hold their piece SHA and length in binary form. Use those directly when entering the component and direct-root tables, rather than allocating textual references and decoding them again. The structured-representation reader, digest checks, component lengths, storage extent accounting, and reachability decisions remain unchanged. This patch does not reuse record observations or change on-disk data.

The isolated binary arm in [MA1766](../MA1766/) moved the grouped fixture from 7.83 to 7.15 ms and removed approximately 2,456 allocations per report. The mixed fixture showed little consistent timing change. Qualified on native B5 legacy/grouped fixtures against the old text inventory, with exact direct/dependency sets, stock stats and pruning/relayout checks, five focus/four race checks, producer identity, and both Linux builds.
