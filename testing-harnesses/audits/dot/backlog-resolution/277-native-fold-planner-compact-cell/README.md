# Native compact folded journal planner cells

**Accepted independent patch**, exact DF147 owner source de6605d6d733d87d1abbf3f839be305e9b36b86d. Reduce newest-map values from 24 to 16 bytes when the verified sequence interval bounds ordinals to uint32; existing uint64 receipt unchanged, two flags occupy high bits of size (max payload+8 is within 30 bits). Wider/unrepresentable sequence intervals select the original wide map and upload maps remain unchanged. No disk-format, row selection, publication or reader behavior change.

Actual complete 4,129-row histories from genuine CLDR bodies, two separately sealed native segments, 16/512/4096 initial keys plus append, delete, and overwrite records. Entire native plan equals verbatim stock planner, including each partial window and forced multipass test partitioning. Offline native fold for two churned lanes produces real runs (2049 original rows, 2033/1537 kept); all expected live objects, deleted roots, overwritten roots and full native deep verification after reopening. Unique lane remains an exact unfurled control. Normal and focused race (25.31s) pass, compiled producer identity pass. Cannot physically construct a >4 billion row interval here; original wider-map branch is retained. Width test derives from verified monotonically increasing sequence interval, not estimated map count.

Across 16 complete plans, 4096-key stock allocation 19,496,576→17,434,240 B (-10.58%); median wall 26.58→21.30 ms. 512-key 13,854,080→13,626,752 B, tiny nearly identical. Timing labels in raw log are hint=1 stock, hint=-1 native candidate; host timing varied, especially one 512-key outlier in both arms. Allocation is repeatable. Exact patch independently replays to 10c46a76330477f9c8f1149176a375be50ac70d5.

Reproduce against DF147, Go1.27, environment ZEROS3_BACKLOG_251_ROOT with real CLDR corpus. TestBacklogFold277Native and TestDF45ProducerIdentity. No combined or cumulative patch.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 52541fff0261b85274980f1dc96d12c14d18f52a8c2aeac077edaa894a63312b, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
