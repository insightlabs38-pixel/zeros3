# DF50 reproduce

From the repository root (Go per go.mod, 4 vCPU; nothing else heavy during timing lanes). Lab sources are
`code/*.go.txt`; the scripts copy them in as `.go` and remove them (never commit them as `.go`).

    D=testing-harnesses/deep-frontier/DF50; S=/tmp/df50; mkdir -p $S
    # correctness, both lanes
    go test -count=1 -run 'TestDF50|TestDF45|TestDF42' .
    ZEROS3_G1_RETIRE_ALL=1 go test -count=1 -run 'TestDF50' .
    go test -count=5 -race -run 'TestDF50ConcurrentPurge' .
    python3 -I $D/code/mutants.py $S/mutants.txt            # 16 mutants, all killed
    # Phase A: the D45-I5 reproduction (incumbent: run inside a worktree of 2d72757c^ or any DF45-DF49 close)
    sh $D/code/stale_table.sh $S/st $S/stale
    # Phase A: producer retrospective over the DF close commits (label=path pairs of `git show <c>:zeros3.go`)
    cp $D/code/zeros3_df50retro_test.go.txt zeros3_df50retro_test.go
    DF50_RETRO="DF24=/path/df24.go ..." go test -tags df50retro -run TestDF50Retro -v . ; rm zeros3_df50retro_test.go
    # dev lab (wholesale vs precise, in process)
    $D/code/lab.sh $S/dev.json
    # frozen confirmations: h50 (engine 718cbe01) and h50b (fresh seeds, churn family)
    $D/code/h50.sh $S/h50 $S/h50s && python3 -I $D/code/h50_rules.py $S/h50
    H50_SEEDOFF=3000 H50_H5=1 H50_R7SEED=9700 $D/code/h50.sh $S/h50b $S/h50bs && python3 -I $D/code/h50_rules.py $S/h50b
    # source map after line moves (comments only; reference: the DF49 close)
    git show a43758fb:zeros3.go > $S/df49.go && python3 -I $D/code/renumber_map.py $S/df49.go zeros3.go
    # producer table after any code edit
    ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run 'TestDF45ProducerIdentity$' .
    # qualification
    scripts/validate.sh fast
    Q_OUT=$D/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
    Q_OUT=$D/raw/authority scripts/validate.sh authority
