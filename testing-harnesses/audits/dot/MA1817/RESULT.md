# MA1817: workspace optimization with real outside packed copies

MA1814 combined workspace candidate on 24 actual Go-source-derived packs, 40% of per-pack keys deliberately shared across sources. An 8-source cap preserves existing copies outside the selected set. Three rotated pairs; the native writer retired exactly eight packs, copied 1,396 records, wrote 2,595,145 B and verified all 96 signed ranges. Only temporary carry bookkeeping changes.

Median allocated bytes fell from 15.88 MB to 15.50 MB (~2.4%), much less than the 20–23% independent large-fixture result. This is a positive scope check, not a universal savings number. The clean patch also caps how much it can reserve based on initial live counts.

Run the root test after applying MA1814's generator to pinned DF79, with the exact LR596 corpus and ext4 **GOTMPDIR**.
