# LR158 complete: validate visible mutations, not acknowledgements

**Process-local generation model, not an engine feature.** MA253 showed why matching before/after identities can miss transient catalog membership. Count the effects of publishing a new descriptor, dropping one, replacing it, failed final sync after visible publish/drop, mutable-root changes, and no-op. Enumerate 937,924 schedule/split cells up to six steps. A candidate read is coherent only if its captured catalog and independent root state coexisted in the same interval.

| Rule | Coherent | Mixed accepted | Explicitly unavailable |
|---|---:|---:|---:|
| Same open file identities at endpoints | 189,869 | 872 | 747,183 |
| Advance epoch only on acknowledged success | 126,330 | 5,506 | 806,088 |
| Two-bit visible epoch | 170,362 | 12,252 | 755,310 |
| Four-bit visible epoch | 36,409 | 0 | 901,515 |
| Unbounded visible epoch | 36,409 | 0 | 901,515 |
| Atomic reference | 937,924 | 0 | 0 |

The four-bit counter cannot wrap in these short schedules; this is not general safety. A failure after rename/unlink can be logically visible before durable acknowledgement, so an acknowledged-only generation is inadequate. An exact generation still cannot pin a file or prevent reclaim; validation needs a separate byte-lifetime proof. The heavy artificial churn makes refusal common; this is not an availability forecast. MA254 checks the visibility bump sites in native code before attempting any default atomic diagnostic change.
