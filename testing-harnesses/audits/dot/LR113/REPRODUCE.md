# Reproduce LR113

Go 1.27. Start with selected MA172 SHA-256
68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.
Generate with code/gen.py BASE hash reuse portable | gofmt. Add
catalog_test.go, proof_test.go, and LR108's put_test.go to a minimal
module. Run TestLR113SnapshotCatalog pinned P2 (GOGC=73) or P4
(GOGC=off), and TestLR113PortableProof separately with -race.
Phase mode 0 retains all descriptors, 1 visitor, 2 hash-only paged
proof, 3 plus reusable descriptor read, 4 plus reusable JSON output.
Earlier panels use the archived code versions and omit later modes.
Mode 3 was repeated on P2 and P4; mode 4 P2 adds the pure serialization
buffer. Explicit GCs bracket each trial; retained heap is not RSS.
