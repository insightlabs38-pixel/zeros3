# MA3336: Check which audit anchors survived the DF103 integration

Compare Go AST declaration byte ranges from the exact read-only
DF99/100 and DF103 source blobs. Of 19 selected declarations,
15 match byte-for-byte: history pruning and its memo, the
journal predecessor and active scans, authority replication,
and the ingest pipeline. The new owner changes maintenance,
delta prefetch and DEFLATE writer behavior and adds loose
chunk packing. [Proof](raw/decls.json).

The integration changed or added seven of 371 root Go/module
files. A matching function is a porting lead, not proof that
its callers or tests behave identically. Never apply a
DF99/100 producer stamp to the new owner. Run focused native
tests against DF103 for any adopted patch.
