# Reproduce LR163

`python3 code/cut_model.py` and `python3 code/rounds.py` reproduce both finite models. Native extraction uses MA262 SHA-256 `109f96379773673517a4d7a452e0d8b57d19fe58f2deb7d31994903214d32612`. Run `python3 code/extract.py path/to/zeros3.go rounds.go`, copy the test beside it, then `go test -race -count=40 -v rounds.go rounds_test.go`. For the expected-failure control use the same extractor with a third argument `negative` and run `go test -v rounds.go rounds_test.go`. That deliberately delays freeze until return at test time only.

Scope: one published object for the crash-cut lane and up to four independent rename callers for the round lane. No actual storage-device ordering, crash orchestration or path mutation is simulated by the native callback test; it exercises only the Go synchronization primitive.
