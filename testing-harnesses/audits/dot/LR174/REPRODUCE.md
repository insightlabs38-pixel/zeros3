Use MA300 on closed DF47, zeros3.go SHA-256
10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4.
Go distribution 1.27 for both compiler and two authentic holdouts (recorded
input SHA-256 in the LR174_BASE rows). Copy code/lr174_alignment_test.go.

    go test -v -count=1 -run '^TestLR174MultipartAlignment$' zeros3.go lr174_alignment_test.go

LR174 columns: family, offset relative to first canonical cut at or beyond
5 MiB, policy (0 fixed, 1 look ahead to next canonical cut), actual displacement,
canonical/source counts, exact spans, whole-object spans starting after the split,
first exact tail hit relative to split (-1 none), last missed tail end, max-sized
missed tail spans, logical bytes lacking an exact span, distinct canonical
digest bytes absent from both source parts. Ignore splits below 5 MiB.
No persistent state changes are asked of the measurement.
