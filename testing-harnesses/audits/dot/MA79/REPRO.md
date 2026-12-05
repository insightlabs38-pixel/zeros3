# Reproduce MA79

Pin closed DF40 `71441eebdf2d614abc7c912fd19a150460d65c1b`, Go 1.27.0,
and verify `raw/source.sha256`. Use the pinned [LR47 acquisitions](../LR47/REPRO.md)
and export `MA79_CORPUS` to the verified ranges. The Go tests check the
source extent hashes again before constructing local Safetensors fixtures.

1. In stock scratch use `ma79_test.go`, `ma79_price_test.go` and
   `ma79_bench_test.go`. In candidate scratch apply
   `patches/selected.patch`, plus `ma79_candidates_test.go`. Run
   `go test -run '^TestMA79' -v zeros3.go ma79*test.go`.
   Set `MA79_REQUIRE_GEOMETRY=1 MA79_REQUIRE_EXACT_PRICE=1` only on the
   candidate when checking its stronger contract.
2. To count complete encodes, run `python3 code/instrument.py OLD NEW`
   on a scratch copy for the same tests. Do not use this temporary call
   counter in a production build. Both applied arms use independent
   local stores, ordinary authority, reclaim, repack, compact, deep
   verification and the same native authenticated GETs after reopen.
3. Run the selected patch under the race detector, single-file standard
   build and vet, and the ordinary native tests from the pinned tree.
   The application-path timings exclude fixture setup and store cleanup;
   repeat paired order under fixed CPU affinity. The component alias and
   ranking tests are not representative end-to-end latencies.
4. Individual patches are independent on the pinned baseline; use
   `code/candidates.py` for combinations. The capture page and small
   eligibility options depend on the counting-capture implementation.
