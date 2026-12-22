# Reuse typed root observation for offload cohort accounting

Depends only on unit 021's `rootDigestView` interface; exact source pin DF125 `acf2bf82de896654b4f975ba9620f85de9106e7e`. Unit 021 engine `5baf2f2778e3daec86065cea37ae3406103370dc` + `changes.patch` gives `2d7c8cdc7433f9c8ad4471b0ccef34f13f3de357`. Replays onto the current cumulative preflight too. No engine format, provider protocol, proof, remote object publication or deletion change. Observer presence and skip-cohort branch are preserved; only the synchronous representation of the same verified digests changes. The ordinary typed scanner's authority refolding has its own independent unit 021 tests.

Actual owned native store with 20,000 current roots and 5,000 historical versions; sealed local physical packs and exact digest table/owner-set comparisons. Each of six runs alternates three string and typed passes per shape. The owner-fold lab uses all local packs, rather than only cold packs in the real offload path, and contacts no remote service. Medians (18 pairs per shape):

| Shape | Time | Allocated B | Allocations |
|---|---:|---:|---:|
| Skip cohort | 60.94→55.13 ms | 39897112→36096864 | 275531→200531 |
| Fold cohort | 72.98→68.80 ms | 40704576→36904632 | 325547→250548 |

Exact order, lengths and cohort members match. Native local loopback offload/read/recall/collect, root-removal hint, quiet-placement hold and recode-offload tests all passed in ordinary and outer-retire lanes; no external provider or end-to-end WAN performance claim. Accept the independent follow-on patch, with explicit dependency, for eliminated digest conversion/temporary allocations. No full gate.

Replay: apply 021, then this `changes.patch`. Reproduce local native scan lab by copying code/ Go files, building `go test -c -tags backloglab -o cohort.test zeros3.go zeros3_backlog_io_lab_test.go zeros3_backlog_cohort_walk_lab_test.go`, running `./cohort.test -test.run '^TestBacklogCohortObserverWalk$' -test.v` in fresh processes. Both engine-arm runs execute both callbacks to check exact equality; separately compiled arms confirm no unrelated code impact. Native tests in the saved receipts exercise the actual offload path against its existing local fixture.
