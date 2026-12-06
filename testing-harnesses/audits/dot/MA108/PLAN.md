# MA108: DEX class-data and code-item traversal

Continue after MA107 string parsing. Re-check the latest truly closed upstream at claim. Preserve native storage and callback contracts; use measurements through LR62 to avoid redoing prior low-yield one-byte changes.

- Profile class-data size quartet, member list shapes, paired access/code varints, offset/slot callbacks and actual metadata inventory. A quartet can be scanned from resident bytes before any callback only when all four are known one-byte values and the checked window covers them. Else original path. Do not move reads or error decisions across the existing k.add boundary or alter ordered slots/Prev links.
- Explore a bounded metadata presize independently across accepted source shapes. Restrict any preallocation before full structural validation to small checked bounds, not claimed raw map counts. Price real byte allocations, stage speed and whole native replay separately.
- Audit class/code header dispatch and nearby try/handler traversal. Search for a separate tested opportunity, not just the first quick patch. ReaderAt widths/order/errors, synthetic crossing/interruptions and complete original output/wire are hard gates. Preserve a tested negative result if claims don't generalize.
- Authenticated callbacks, component wire and source bytes stay unchanged. Publish only audit/dot.
