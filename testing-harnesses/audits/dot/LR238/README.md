# LR238: costing existing compiled history when new transforms are disabled

On qualified DF49 before MA451, use existing native pin/relative records on the original Lua, nginx and zlib pairs. The layout variants use the same exact byte checks as LR234/LR236. Build the optimizer graph with **new compiled candidates off**, select its current on-disk options, and ask its actual cost model for the same 4 KiB offsets used by the served reader. No optimizer application or cache writes. The store still serves its compiled representation.

| Original pair | Cold measured p50 32 KiB / 8 KiB | Predicted p50 32 KiB / 8 KiB | Generic model p95 components 32 KiB / 8 KiB |
|---|---:|---:|---:|
| Lua | 2.11 / 2.18 ms | 0.562 / 0.660 ms | 2 / 2 |
| nginx | 3.45 / 3.47 ms | 0.562 / 0.660 ms | 2 / 2 |
| zlib | 3.36 / 4.42 ms | 0.562 / 0.660 ms | 2 / 2 |

Actual native p50 prefers 32 KiB in these cold process-cache samples, but the generic model's repeated 2-record p95 and nearly identical family values conceal the very different work under the representation. Absolute milliseconds also depend on hardware/system cache; the meaningful mismatch is in model inputs. Source inspection: `keepOpt` uses generic `layoutLinear` for an existing compiled object unless `CompiledTransforms` is on; with it on, it profiles the actual frame program and source closure. Disabling generation does not stop existing recipes being served. This test reports the fallback and does not claim the exact profiled path fails.

Next: compare the two model paths on the **same** stored bodies and exact component touches. Measure optimizer cost of profiling existing content before proposing a policy change. Cold means process-cache cold, not freshly read from media. No format or policy change in this unit.

Reproduce on the exact MA449 DF49 overlay with the LR234 setup helpers and original LR222/LR236 inputs. Add the included test and run `LR222_INPUT=… LR236_INPUT=… go test -count=1 -run '^TestLR238NativeRangeCostModel$' -v`.
