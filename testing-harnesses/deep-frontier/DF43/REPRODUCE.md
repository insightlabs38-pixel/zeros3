# DF43 reproduce

From the repository root at the DF43 close (Go from go.mod, 4 vCPU, idle machine for timing lanes):

    # holdout (about 15 min); then the rules
    testing-harnesses/deep-frontier/DF43/code/h43.sh /tmp/h43
    python3 testing-harnesses/deep-frontier/DF43/code/h43_rules.py /tmp/h43
    # dev lanes: one run of the integrated workload with CPU/RSS
    go test -c -o /tmp/z.test . && testing-harnesses/deep-frontier/DF43/code/run1.py /tmp/r.json /tmp/z.test 1
    # Phase A lab (heap peak owners, timeline, maintenance scale, merge lab)
    cp testing-harnesses/deep-frontier/DF43/code/zeros3_df43lab_test.go . && go test -tags df43lab -c -o /tmp/lab.test . && rm zeros3_df43lab_test.go
    ZEROS3_DF43_HEAPDIR=/tmp ZEROS3_DF39_PROFILE=1 /tmp/lab.test -test.run '^TestDF43(HeapPeak|Timeline)$' -test.v
    ZEROS3_DF43_MAINT=1000,10000,40000 /tmp/lab.test -test.run '^TestDF43MaintScale$'
    ZEROS3_DF43_MERGE=7 /tmp/lab.test -test.run '^TestDF43MergeLab$'
    ZEROS3_DF38_SCALE=1 /tmp/z.test -test.run '^TestDF38MetadataScale$'
    # regressions
    go test -count=1 -run '^TestDF43|^TestDF28WarmVerifyExact$|^TestDF38' .
    # qualification
    scripts/validate.sh fast
    Q_OUT=testing-harnesses/deep-frontier/DF43/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
    scripts/validate.sh authority
