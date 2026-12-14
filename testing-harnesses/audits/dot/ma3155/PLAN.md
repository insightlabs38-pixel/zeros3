# MA3155 — actual signed donor cache lifetimes across many pack repairs

MA3143's lookup and retained-byte results were modeled, while the stock
signed repair controls covered a single pack. Exercise real sealed packs
with disjoint donors plus four physical copies of one donor and a
signed local peer. Both arms must restore exact original physical bytes,
pass repeat repair with zero transfers, and preserve peer requests, bytes,
recovery and healthy proofs. Compare peak logical capacity of actually
held donor slices (no process RSS or throughput interpretation). The
candidate is the unchanged MA3143 lifetime policy, with test-only
report observation, not a new cap or a policy integration.
