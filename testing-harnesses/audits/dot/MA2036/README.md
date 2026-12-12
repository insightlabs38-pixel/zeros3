# MA2036: ten exact DF80/DF81 audit improvements, tested together
Base `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Engine baseline `35aa81b3156f777d4d929b35fd3ea93998caff60`;
patched engine `1953d847c71629f22ccccf0913e07c5709e136af`.

- MA2012: all six backup buffer, verifier and index improvements.
- MA2019: large explicit recall selection and dry-run no worklist.
- MA2024: reuse per-fill and per-seed disk serialization scratch.
- MA2034: per-write filesystem check from the held descriptor.
- MA2035: exact recency list for large tracked cache-file rosters.

Complete standalone patch with regenerated current source identity.
O/P producer sums, validation, signed wire layout and recall
worker settings stay the same. It does not include experimental
coalesced backup restore, hot promotion, scoped verification,
aligned cache format, or hedged requests.

23 focused, 22 race, Linux amd64/arm64. A separate replay verified
that the 23-test receipt can be reused across ephemeral compiler
scratch paths while preserving the exact tested inputs. Apply
this patch once, not in addition to its standalone components.
The portable script prepares or tests an exact temporary package.

The combined harness drains the signed recall replay's background
reads before the next test changes the shared cache-size knob.
This is test-only cleanup; the production patch was unchanged.
The first combined race attempt exposed the missing test join;
the corrected rerun is the qualification receipt.
