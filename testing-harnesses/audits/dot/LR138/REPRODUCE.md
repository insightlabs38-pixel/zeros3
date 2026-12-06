# Reproduce LR138
Restore selected MA210 (../RECENT_DF45.md), copy the two code/*_test.go.txt
files into a disposable *_test.go tree next to zeros3.go and go.mod.
Go 1.27. Compile one test binary. Use MA210's small-36 and mixed-36
native extent fixtures. Set LR138_SRC to each store root, LR138_ROOT to
dedicated ext4 scratch folders named small and mixed. Run
TestLR138PackedSeal with LR138_REPS=12. It writes width 4/12/64 with
a side index; the width 1 arm uses the native files. TestLR138WholeProof
runs against the same scratch twice (GOMAXPROCS 1 and 4) and independently
verifies complete inner/outer hashes and existing segment index semantics.
For isolated punch tests run code/punch.py with the parent of the small
and mixed packed output directories and the MA210 ext4 fixture parent.
Never pass production paths. It verifies source digest and layout, copies
the offline pack, punches aligned dead slices on the copy, and checks
all survivor digests; no live file or descriptor gets modified.
