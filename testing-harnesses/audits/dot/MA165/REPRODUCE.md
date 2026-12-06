# Reproduce MA165

Go 1.27; use the detached DF44 selected chain through MA164
(8b2561840db6282451d2bac806585c013eb0eabc2d0e02fd4a2a97b805ce767c).
Generate zeros3.go with code/gen.py BASE paired then gofmt. Add
caps_test.go.fixture as part_panel_test.go, encoded_caps_test.go.fixture
as encoded_test.go, wrapper_test.go and mix_test.go.
Modes 0 ordinary, 1 handle, 2 handle+128 KiB, 3 128 KiB without handle,
4 handle+256 KiB, and 5 handle+64 KiB. Use GOGC=73 and pinned P2/P4.
The earlier native-p4/encoded/loose logs predate modes 4/5 and use
gen-v1.py with part_panel_test.go and encoded_test.go. For true loose
start the process with ZEROS3_DIRECT_PACK_MIB=0 and
ZEROS3_INGEST_ABLATE=nopipe. For concurrent and DEFLATE pressure rows,
use GOMEMLIMIT=48MiB or 24MiB respectively.

Apply selected.patch to BASE for native qualification. Copy only
qualification_test.go into the complete prepared suite with testdata.
The 128 KiB preview is an alternative, not an additional patch.
