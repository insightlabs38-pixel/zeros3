Base: closed DF47 and selected MA288 reconciliation, exact zeros3.go SHA-256 19baf36cd93989ae4025d8afaa05af2588d1368ad2dfced52b10ab16b78e6786. Apply patches/selected.patch to obtain 056eca6048f46eaacbec04efc35e5ae85310d7cea865296cc5414a0e07bdade0. Go 1.27, local ext4, GOMAXPROCS=2, CPU affinity 0,1, GOGC=73 and GOFLAGS='-p=1 -buildvcs=false'. Read/write scratch packs only.

    go test -v -count=1 -run '^TestMA290SameDescriptorKeepProof$' zeros3.go ma290_keep_gate_test.go

Arms: 0,3 same stock; 1 single descriptor with fresh workspace; 2 single descriptor and reuse existing per-operation verifier workspace. Lanes: raw, compressible, mixed. Shapes: valid, final index tuple differs, planned identity differs. Logs record width, lane, shape, round, arm, count, visited records, cumulative heap and elapsed ns.

On full exact DF47 test overlay including the MA288 parallel dispatch check (code/ma288_carry_test.go in MA288):

    go test -short -v -count=1 -run '^Test(MA290SameDescriptorKeepProof|Repack_KeepUnchangedChecksReplacement|DF47PlainCarry|MA288ParallelCarryDispatch)$' .
    go test -race -short -v -count=1 -run '^Test(MA290SameDescriptorKeepProof|Repack_KeepUnchangedChecksReplacement|DF47PlainCarry|MA288ParallelCarryDispatch)$' .
    go vet zeros3.go
    go build zeros3.go

The structural comparison does not authenticate bytes by itself. All admissible candidates still reach the original exact physical proof. The caller's original stage/publish/retire flow is untouched.
