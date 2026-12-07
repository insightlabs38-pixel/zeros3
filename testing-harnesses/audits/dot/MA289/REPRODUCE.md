Use the exact MA288 forward DF47 candidate (raw SHA-256 19baf36cd93989ae4025d8afaa05af2588d1368ad2dfced52b10ab16b78e6786) and copy code/ma289_same_codec_test.go. Go 1.27, GOMAXPROCS=2, affinity 0,1, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', local ext4 scratch.

    go test -v -count=1 -run '^TestMA289SameCodecNotSameReplacement$' zeros3.go ma289_same_codec_test.go

Native stage pack format, native decode and SHA, and native proof callback; only the alternate encoding is test-generated using Go stdlib DEFLATE levels. Arm 0 and 2 run the existing recompress + compare predicate independently; arm 1 keeps the native decoded digest verifier but removes physical equality from the acceptance predicate, for diagnosis only. This change was not applied to production code. Staged packs exist only in t.TempDir. Source pack recovery and earlier simpler KeepUnchanged cases are covered by the existing suite and unchanged.
