Closed DF46 git 1c8e7a66fac81a253369c3d376e054fe6765d228, raw engine SHA-256 d892969988ceacbde54594633b0e108bcd89278059cdcd10c62c4b3c3d3bdcb0. Latest audited overlay base on DF46: selected MA286, source SHA-256 9d2f95c297e444f87f59cb5f3b7cc614bdf96370ff9bea401d21ea37b1e430db. New closed DF47 and exact merged source are pinned in README. In a disposable DF47 checkout that has the matching tests:

    cat /artifact/patches/df47-audit.patch.part-* > /tmp/df47-audit.patch
    sha256sum /tmp/df47-audit.patch
    git apply --check /tmp/df47-audit.patch
    git apply /tmp/df47-audit.patch
    sha256sum zeros3.go

The split concatenates to the single unified patch whose SHA-256 is recorded in raw/aggregate-patch-sha256.txt. Its chunks are storage pieces, not independent patches. Starting source must be the closed engine, not the historical code at the root of the publication branch. No merge, checkout, or push against development is needed.

To reconstruct conflict handling independently, run git merge-file -p with new raw DF47, raw DF46 common ancestor, and the selected MA286 source, labeled DF47 / DF46 / MA286 respectively. First conflict: use the existing transport closure interface and substitute the attached DF47 codec-returning carry check as shown by the aggregate patch. Second conflict: retain the existing encode(data) helper and avoid any duplicate carry check or reusing a worker reader across workers. Then gofmt and verify the exact SHA again.

Use Go 1.27, GOMAXPROCS=2, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', local ext4 scratch. Use current DF47 test files including modified zeros3_df46_test.go and new zeros3_df47_test.go. Add the original exact MA283, MA284, MA285 and MA286 tests and code/ma288_carry_test.go. Basic validation:

    go test -short -v -count=1 -run '^Test(DF47|DF46(Carry|Native)|DF45ProducerIdentity|MA28[3456]|MA224)' .
    go test -race -short -v -count=1 -run '^Test(DF47(PlainCarry|RawCarry|PresetKeep|KeepRefused|CtxCover)|MA28[3456]|DF45ProducerIdentity)' .
    go test -v -count=1 -run '^TestMA288ParallelCarryDispatch$' .
    go test -race -v -count=1 -run '^TestMA288ParallelCarryDispatch$' .
    go vet zeros3.go
    go build zeros3.go

No complete root-suite, production bandwidth or hardware power-loss claim for this overlay. DF47 developer qualification receipts refer solely to its own closed source.
