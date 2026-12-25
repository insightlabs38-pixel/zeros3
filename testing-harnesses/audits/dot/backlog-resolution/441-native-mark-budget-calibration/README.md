# 441: native mark budget calibration

Native mark-memory calibration on seven actual stores, three replicates each, full reachability and exact object/snapshot/deep checks. Initial fixture pathname mistake preserved, corrected retry passed. Model based on root and ingest row count predicts 1,008,371 B for 512 small current roots but sampled extra heap 7,757,080–7,784,152 B; misses by 7.7x. History arm predicts 2,016,742 B vs 1.90–1.91 MB; chunk-rich 378,409 vs 280–294 KB; snapshot 1,470,849 vs 1.22–1.30 MB. Sampled heap is lower bound on peak, not a hard memory measurement; current admission cannot be tightened based on this model. Investigate manifest/pack path-specific allocation with retained live-set and GC distinctions rather than global per-root bound.

Use exact owner DF151 engine, Go1.27 and ZEROS3_BACKLOG_251_ROOT.
