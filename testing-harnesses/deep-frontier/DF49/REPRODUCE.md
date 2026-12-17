# DF49 reproduce

From the repository root at the DF49 close (Go per go.mod, 4 vCPU, nothing else heavy for timing lanes).
Lab sources live in `code/*.go.txt`; copy them into a build directory as `.go` (never commit them as `.go`).

    S=/tmp/df49; D=testing-harnesses/deep-frontier/DF49/code; mkdir -p $S/cand $S/tmp
    # candidate lab binaries (Phase A/B sweep and h49 life harness)
    cp go.mod *.go $S/cand/
    cp $D/zeros3_df49lab_test.go.txt $S/cand/zeros3_df49lab_test.go
    cp $D/zeros3_df49life_test.go.txt $S/cand/zeros3_df49life_test.go
    cp $D/zeros3_df49life_cand_test.go.txt $S/cand/zeros3_df49life_cand_test.go
    (cd $S/cand && go test -tags df49lab -c -o $S/lab.test . && go test -tags df49life -c -o $S/h49-cand.test .)
    # incumbent life binary (DF48 close, mark memo)
    git worktree add --detach $S/base 3ab035dd
    cp $D/zeros3_df49life_test.go.txt $S/base/zeros3_df49life_test.go
    cp $D/zeros3_df49life_base_test.go.txt $S/base/zeros3_df49life_base_test.go
    (cd $S/base && go test -tags 'df49life df49base' -c -o $S/h49-base.test .)
    # Phase A/B sweep: graph arm, then the DF48 memo arm of the same binary (add ZEROS3_DF49_PROF=dir,
    # ZEROS3_DF49_PROFALL=1 for per-pass CPU profiles, ZEROS3_DF49_VERIFY=1 to check every incremental usage,
    # ZEROS3_DF49_LOOSE=1 ZEROS3_DF49_SIZE=8192 for loose files)
    ZEROS3_DF49_EXPLICIT=1 ZEROS3_DF49_MAINT=200000 TMPDIR=$S/tmp $S/lab.test -test.run '^TestDF49MaintScale$'
    ZEROS3_DF49_GRAPH=0 ZEROS3_DF49_EXPLICIT=1 ZEROS3_DF49_MAINT=200000 TMPDIR=$S/tmp $S/lab.test -test.run '^TestDF49MaintScale$'
    # h49 confirmation (seeds 4901-4903) and its rules
    TMPDIR=$S/tmp $D/h49.sh $S/h49 $S/h49-base.test $S/h49-cand.test
    python3 $D/h49_rules.py $S/h49
    # correctness and mutants
    go test -count=1 -run 'TestDF49|TestDF48|TestFB03_Idle|TestDF27' .
    python3 $D/mutants.py "$PWD" $S/mut
    # qualification
    scripts/validate.sh fast
    Q_OUT=testing-harnesses/deep-frontier/DF49/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
    scripts/validate.sh authority
