Use DF47 through selected MA295, zeros3.go SHA-256 efba7b51ec9b7faac2969ae282263191299658f2ac51350f1d5998c1944ea0f5. Copy both Go test files. Go 1.27, GOMAXPROCS=2 CPU affinity 0,1, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', local ext4.

    go test -v -count=1 -run '^TestLR172(SchemaAwareParsing|GeneratedListForms)$' zeros3.go ma295_list_test.go lr172_list_token_test.go

This measures XML decode only, and uses no custom token lexer and no actual provider. Stock and proposed dispatch both use encoding/xml. The study does not replace MA295's documented network error and body-limit checks.
