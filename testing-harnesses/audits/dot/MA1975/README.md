# MA1975 — combined portable bundle changes

One applied patch combines MA1965, MA1968, MA1970, and MA1971 with
one regenerated producer source stamp. The producer declarations
and prior signature values were checked independently. Native
engine Git blob: `e0d6cd16f251f0b6fbe735c72d0eabab2f78835a`.

Ran 13 focused and 12 race tests including exact portable bundle
lifecycle, mixed raw/deflated full followed by zero-payload delta,
pack representation independence, sort equality and plan ownership.
Both Linux amd64 and arm64 built; arm64 was not executed.
No whole-export speedup inferred from the isolated tests.

Run the top-level `reproduce-df79-bundles.sh` in `combined` mode.
MA1976 has a separate patch and was not included.
