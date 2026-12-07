# DF48 reproduce

From the repository root at the DF48 close (Go per go.mod, 4 vCPU, nothing else heavy for timing lanes).
Lab sources live in `code/*.go.txt`; copy them into the root as `.go` to build, then remove them.

    S=/tmp/df48; mkdir -p $S
    # incumbent lab binary (DF47 close, no memo)
    git worktree add --detach $S/base 7c4bd244
    for f in zeros3_df48lab_test zeros3_df48life_test zeros3_df48lab_base_test; do
      cp testing-harnesses/deep-frontier/DF48/code/$f.go.txt $S/base/$f.go; done
    (cd $S/base && go test -tags 'df48lab df48base' -c -o $S/h48-base.test .)
    # candidate lab binary
    for f in zeros3_df48lab_test zeros3_df48life_test zeros3_df48lab_reuse_test; do
      cp testing-harnesses/deep-frontier/DF48/code/$f.go.txt $f.go; done
    go test -tags df48lab -c -o $S/h48-cand.test . && rm zeros3_df48lab_test.go zeros3_df48life_test.go zeros3_df48lab_reuse_test.go
    # Phase A: pass cost by population (add ZEROS3_DF48_PROF=dir for profiles, ZEROS3_DF48_REUSE=1 for the memo)
    ZEROS3_DF48_SIZE=1024 ZEROS3_DF48_MAINT=200000 $S/h48-cand.test -test.run '^TestDF48MaintScale$'
    # confirmation (h48: seeds 4801-4803; h48b used H48_SEED0=4810 with the rejected compact candidate)
    testing-harnesses/deep-frontier/DF48/code/h48.sh $S/h48 $S/h48-base.test $S/h48-cand.test
    python3 testing-harnesses/deep-frontier/DF48/code/h48_rules.py $S/h48
    # regressions and fuzz
    go test -count=1 -run 'TestDF48|FuzzDF48|TestFB03_Idle|TestDF27' .
    go test -run '^$' -fuzz '^FuzzDF48BinaryManifestRows$' -fuzztime 30s -fuzzminimizetime 1x .
    # qualification
    scripts/validate.sh fast
    Q_OUT=testing-harnesses/deep-frontier/DF48/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
    scripts/validate.sh authority

Note: the h48 cells were measured on engine 35e458c1; the final engine differs by the memo cost estimate (264 ->
414 B per single-chunk entry; no h48 cell reaches the 64 MiB budget either way) and source-map line numbers.
