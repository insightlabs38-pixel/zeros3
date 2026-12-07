Use the selected MA283 chain built on closed DF46 1c8e7a66fac81a253369c3d376e054fe6765d228. Required zeros3.go SHA-256: 56673736bd0ed4baf64d405095270cf62a965b1cc4e71f3f605e57e67609182a. Copy code/lr168_cohort_test.go alongside. Go 1.27, GOMAXPROCS=2 on CPUs 0,1, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', ext4 scratch.

    go test -v -count=1 -run '^TestLR168NativeCohortProof$' zeros3.go lr168_cohort_test.go
    go test -race -v -count=1 -run '^TestLR168NativeCohortProof$' zeros3.go lr168_cohort_test.go
    python code/epoch_model.py

Rows print root count, shared key count, scope shape (0 one scope, 1 split owners, 2 split generation), repetition, arm (0/2 sequential native oracle, 1 proof grouping), GETs, whole payload bytes and ns. Request fixtures are deterministic and disposable. Existing authorization and registry verification are modeled preconditions, not replaced. The initial pilot counted bytes after the server write, which could race with counter resets at the client. The corrected harness counts fixture bytes before writing, rejects short/error writes and checks actual accepted native client GetBytes independently. Its initial log is excluded from the summary.
