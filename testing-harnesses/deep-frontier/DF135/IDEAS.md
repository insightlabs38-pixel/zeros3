# DF135 ideas (beyond this mission), ranked by expected effect and evidence

1. **Static coding inside constructed references (DF132).** Relative programs and 32 KiB pages are still DEFLATE. Pages would gain about 8% by the record panel;
   programs average a few KB, where table headers eat the gain unless several records share one set of tables.
2. **Tables shared by a pack.** 60-300 bytes of code lengths per block are 1-4% of a 16 KiB record and all of the loss on small JSON programs. A few table sets per pack,
   named by a record, would bring records under 4 KiB and small frames in. Needs a dictionary-like record and its lifetime rules.
3. **Literals predicted by the base.** 77% of program bytes are literals between copies. The base bytes on the running diagonal predict many of them
   better than any static context; residual copies only take the runs where most bytes agree.
4. **Dense frames of static columns with LZRC literals** for archives: about 2% below pure LZRC on programs (operations 398 against 479 KB), decoding faster.
5. **Planner trials with the static coder's prices per frame** instead of one expected ratio; only worth it if its encoder gets near DEFLATE's speed.
