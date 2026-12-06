# Reproduction

Base: MA149-selected source a9fccd8339de8f450b4db9b3030016fb419d2888a604ceb97e1c0d64adb9dc15.
Selected: b9fa854701fcbcefe23d3c898893d3535f5d684a39e1efa31f8955f1931f874c.
Apply patches/selected.patch to an exact scratch copy of base zeros3.go.
Do not apply LR90's read-side prototype. Retain the already-tested MA148
validation-only helper and MA149's fixture reset adaptations.
Generate the same-binary alternatives with variants150.py BASE lab FILE
and nodict150.py ALL FILE lab; add builder150_test.go, headers150_test.go,
rotate150_test.go and the earlier MA147 fixtures. Run TestMA150SidecarParity
against base and TestMA150HeaderPass against selected. Go 1.27.0,
GOMAXPROCS=2, GOGC=73, pinned CPU pair; 4 × 120ms Go benchmark cells.
For the matched rotation, run TestMA150RotatingLanes; its 360 cells
alternate file and memory, with all six possible positions per reader.
Concatenate raw/rotate-NN in lexical order for rotateStats150.py.
Raw "screen" and "header" benches are summarized by stats150.py.
The latter compares dictionary-free read elimination with the other
three switches already on. Neither claims physical storage throughput.

Optional last ablation: use reuseheader150.py ALL_NODICT FILE lab to
produce buildSidecar150reuseHeader, and again on MA149 with a function-name
substitution to buildSidecar150reuseOnly. Add headerReuse150_test.go.
The two variants are layered separately and are not part of selected.patch.
