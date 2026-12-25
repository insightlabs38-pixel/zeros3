# 442: native local cache census

F24 native local cache census actual 6 optimized Go/ELF sources, 2/16/64 MiB independent per-cache settings, exact reopen/cold/hot/shift/whole/snapshot and deep validation. Corrected snapshot path after initial fixture error (original receipt kept). Combined charged bytes after snapshot 5,476,035 / 23,254,403 / 23,897,808; configured tracked budgets 27,262,976 / 100,663,296 / 352,321,536. Whole p95 941.328 / 91.103 / 74.218 ms, snapshot p95 5.735 / .574 / .164 ms; cold p95 6.977 / 3.896 / 11.142 ms, hot p95 .733 / .052 / .100 ms, showing no monotonic latency guarantee. Whole live heap 45.74 / 63.90 / 64.23 MB; baseline relative heap differs across stores, so no claim of complete cache accounting or globally optimal budget. Candidate adaptive policy requires repeated weighted mixed workloads and complete account of shared memory. No default change.

Exact DF151 owner source 41fabe8c60e7769a411d3dde0321347790e42840, Go1.27, ZEROS3_BACKLOG_251_ROOT.
