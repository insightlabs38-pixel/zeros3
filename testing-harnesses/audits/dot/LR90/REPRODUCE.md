# Reproduction

MA149 selected source SHA-256 a9fccd8339de8f450b4db9b3030016fb419d2888a604ceb97e1c0d64adb9dc15.
Create scratch packages with that zeros3.go and go.mod. For projection
apply projection-{1,8,32}.patch separately, use the provided generators to
regenerate, and add projection90_test.go. The original-row same-loop patch
is independent. Native packages inherit the MA149 and MA147 fixture tests;
use both LR90 fixture adapters for private field assertions in the projected
workspaces only. Preserve original bytes and path/digest identity.

Run the raw CPU and memory grid via harness/grid90.sh; Go 1.27.0,
GOMAXPROCS=2, GOGC=73, pinned CPUs, rotating fixed order.
Run stats90.py and ablation90.py against raw outputs. Timing matrix has
Archived combined logs can be split using harness/split90.py SRC DST.
512 observations across 32 shapes/operations and 4×4 process cells.
Ablation has 144 observations (12 shapes/operations × 3 × 4) and compares
the identical binary search loop over stock rows vs compact wire.
TestLR90Resident deliberately shares one preallocated backing slice across
24 parses per cohort; report the allocation beyond that backing once per index.
Selected experimental stride 8 source SHA-256 dbf546559bc37c51abb1c9440040b3252a855bcf6fb051581e9ebfe7c7b46536.
TestLR90ActualRemote compares both requested ranges and the returned block
coverage on loopback-backed real sealed packs; this is not a WAN benchmark.
