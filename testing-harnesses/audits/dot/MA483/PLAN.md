# MA483: fixed-work CPU attribution for Parquet slab reads

**Active.** Compare ordinary and slab code on 16/128/1,024-column persisted native reads under the same Go toolchain. Each repeat does exactly 24 byte-checked 4 KiB reads on an already-open physical root, collecting GC before the sample and explicitly checking zero collections inside it. Report process CPU (user+system) and wall separately and preserve the unchanged narrow control. This is diagnosis of MA480's wall-time disagreement, not a proposed change. Copy the test as .go into both exact MA480 forward source trees.
