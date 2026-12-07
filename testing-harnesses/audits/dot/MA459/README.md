# MA459: freeze the three predefined FSE encoding indexes
**Independent defensive patch, qualified.** The lookup tables are shared across parser/replay instances. Startup prepared their symbol indexes, but the lazy inverse introduced later could still mutate those shared tables during ordinary concurrent use. Complete initialization of the inverse before publishing predefined tables. Frame-local dynamic tables remain lazy. No layout change, no extra per-read memory or locking.

The three additional eager inverse payloads total 13,248 bytes (same payload eventually reached by hot tables). On the candidate the focused ordinary concurrent predefined-state checks and 8 exact parse/replay cells passed with the race detector. Vet passed. This tests the intended immutable behavior, not adversarial inputs.

Base `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`; candidate `c39d57158735bbdd0f69b4a77abd97b53f68d2804055b2f66fc8c10790f57626`. Add ma459_predefined_test.go plus MA455's fixture harness, then `go test -race -run '^TestMA45(5|9)' -v -count=1` and `go vet ./...`. Selection still requires a combined targeted store-seek proof.
