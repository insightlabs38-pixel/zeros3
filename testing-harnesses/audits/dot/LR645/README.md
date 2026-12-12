# LR645: serial grouping against actual DF80 concurrent recall
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine `35aa81b3156f777d4d929b35fd3ea93998caff60`). Both arms used
signed Range-GETs from the local backend. Restored pack bytes matched
for all 18 runs; stocked stores reopened and replayed all fixture objects.

- Dense bundled recall: 32 → 9 GET, 33,055,218 → 33,079,374 B
  (+0.073%). At 80 ms/request the serial candidate ran 830–834 ms,
  stock 956–968 ms; no-delay candidate 105–107 ms, stock 62–74 ms.
  The 15 ms pair did not agree on direction.
- Ordinary singles (8 GET) and a quarter of members (9 GET) did not
  coalesce. The serial candidate consistently lost at 15 and 80 ms.
- Timing is directional: candidate always first, and staged copy/sync
  is not full stock recall publication/install. Synthetic fixed backend
  delay, not cloud RTT and not an S3 price projection.

Do not carry over the DF79 serial patch. Test independent coalesced
windows at the same four-worker limit while retaining singleton fallback.

For replay copy the test and LR629 helper into the pinned package,
then run `go test -short -run '^TestLR645CurrentConcurrentRecallAgainstGrouping$' -count=1 -v`
on Linux with Go 1.27. The corpus generator is the existing DF38 test.
