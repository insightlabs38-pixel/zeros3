# MA131 complete: avoid general-purpose parsing on canonical range replies
Select both the exact expected Content-Range comparison and direct outbound Range formatting. The former renders the known range into a stack buffer and compares it to the response. All other replies still use the incumbent parser and diagnostic. The outbound change uses the same decimal range spelling when it writes the header. This changes no signature inputs, response policy, cache contents or wire layout.

| Experiment | Baseline | Selected |
|---|---:|---:|
| Exact inbound range check | 2,185 ns, 224 B, 11 allocations | 60 ns, 0 B, 0 allocations |
| Local one-page cold operation, confirmation | 22,532 B, 106 allocations | 22,380 B, 96 allocations |
| Local eight-page cold operation, confirmation | 139,041 B, 127 allocations | 138,888 B, 117 allocations |

The isolated exact checker consistently improved in six paired rounds. The first cold transport panel was favorable but the confirmation had paired ratios 1.049 and 1.008 for one and eight pages, so there is no demonstrated end-to-end timing gain. The outbound allocation benefit was one allocation beyond the inbound shortcut in both confirmation cohorts. The mixed-deviation panel contains both exact responses and fallback cases and should not be read as a speedup of the legacy parser.

Checked byte-exact operations and identical diagnostic strings on 32,768 realistic reply rows plus 3,000 signed-integer boundary rows. The extracted parser race run, focused signed/emulated native remote cases, cached streaming/retry and sparse ownership controls, standalone build and vet passed. No full suite, real WAN, or workload proportion was inferred. Caller/path inspection connects the change to every ordinary successful 206 in getInto, but only the fixed local transport measured allocations here.
