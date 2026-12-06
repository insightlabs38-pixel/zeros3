# Reproduce LR102

Use a detached DF44 scratch module with the selected chain through MA164
(8b2561840db6282451d2bac806585c013eb0eabc2d0e02fd4a2a97b805ce767c).
Use Go 1.27, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', pinned P2/P4.
Generate zeros3.go with code/gen.py BASE paired. Install wrapper_test.go
and complete_test.go for the initial panel. For held readback copy
held_test.go.fixture as held_test.go. Mode 1 borrows a handle, mode 2
coalesces caller reads, mode 3 combines. The truth of packed/loose
classification is the LR102FIX counter, not the subtest label.
Set ZEROS3_DIRECT_PACK_MIB=0 and ZEROS3_INGEST_ABLATE=nopipe before
starting the process to repeat the true-loose subtest.
Apply code/shape_inject.py to the paired source and add shape_test.go
and complete_test.go for the 250 µs controlled-delay and error checks.
The three preview patches are alternatives and none enters the selected
source chain. Apply one to the original base, not to another candidate.
