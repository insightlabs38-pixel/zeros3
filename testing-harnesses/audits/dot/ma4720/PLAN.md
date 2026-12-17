# MA4720: repeat metadata classification with an actual persisted locator level

Repeat the MA4716 native packed fixture with the codebase's existing
small-test resident budget helper, require a persisted locator run,
and compare the stock primary sweep, one-by-one direct lookups and
the existing batched locator lookups with exact membership. Include
sparse and denser real root counts, and keep ordinary/race separate.
This is steady-process storage-backed lookup; mmap/page-cache reuse
is allowed and cold-device throughput is not claimed. No default
selector until the real persisted control and path behavior are known.

The first compile was killed before a test ran. Retry builds the
same complete engine with just this fixture file, inlining the two
existing DF21 test setup calls (resident budget, owner open/merge
wait). It does not change the persisted-locator budget or checks.
