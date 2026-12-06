# Reproduce MA164

Use a detached DF44 scratch module and selected patches through MA163
(c679fce201e09f4f0069facd1e5af5c6c6055e3781c43474377f60e8c0e25e33).
Run Go 1.27, GOGC=73, GOFLAGS='-p=1 -buildvcs=false' at pinned P2/P4.
Generate the combined candidate by passing BASE through code/parts.py,
gofmt, then code/uploads.py with mode selected, then gofmt again.

Part × density: use code/partpair.py BASE COMBINED plus code/part_holdout_test.go
and wrapper_test.go. 0=base, 1=bitmap threshold without probe, 2=selected.
The duration and allocation fields aggregate 12 exact native page calls.

Active uploads: generate with code/uploads.py PARTS_ONLY paired, then
use code/upload_holdout_test.go and optionally upload_mix_test.go.
0=baseline; 1=under-lock prefilter; 2=after-unlock compact prefilter;
3=2 plus typed sort; 4=3 plus flat shortlist; 5=1 plus typed sort and
shortlist. The earlier uploads-p4 logs used the initial fixture and modes 0–4.
Sorted raw/name-*.log parts form each original raw transcript.
The supplied split patches are alternatives to the combined patch.

For selected native tests use the full prepared DF44 test module and
testdata plus code/signed_test.go. See TESTING.md for receipts.
