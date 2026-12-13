# MA2827: qualify the bounded small all-raw verifier patch

Only the full verifier for fully buffered packs up to 256 KiB, with no
coded records, dictionaries, acceptance callback or salvage callback,
can borrow payload bytes. Keep the exact record header, logical SHA and
body proof. Compare V1/V2 staged pack identities to the archived raw
publication anchor while exercising the full verifier explicitly. Add
focused/race native remote recall and proof-cache tests plus both Linux
builds; do not infer normal direct-PUT or GET speed from this benchmark.
