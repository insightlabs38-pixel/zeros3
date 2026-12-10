# MA775: Borrow archive verification's existing frame buffer

Exact standalone DF63 candidate. The first physical archive pass has already allocated a bounded frame; once it completes, the exact tree pass fills that same frame rather than allocating each read. Decoded keys and objects are owned before any next raw read. Archive size, lookup locations, read count, page SHA, topology validation and exact checkpoint comparisons remain unchanged.

Actual native verification: 960 rows/19 pages allocated 0.857× bytes; 2,880 rows/49 pages 0.852×, with reductions in all nine rounds per shape. Ordinary snapshot scan was neutral (1.000× bytes), as expected. CPU medians 0.956×/0.945× with variability; no latency claim. This reduces transient bytes, not file size or page-cache use.

Five focused Linux amd64 race tests passed: repeated native archive verification, checkpoint/history/multipart/tail agreement, exact archive comparison, canonical order and limits, and producer identity. The cloud interruption left no completion marker for the first attempt, so that partial run was not used. Exact zero-fuzz patch reapplication reproduced source SHA-256 `0edfc65779b100c4e9e14623b0f35d462a4211f79ecefff2ccd3ea5792fb2914`. No full-suite or production merge. Rename .go.txt test files when copying into the pinned engine test workspace.
