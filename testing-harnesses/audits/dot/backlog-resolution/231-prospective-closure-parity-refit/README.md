# F47-I4 prospective closure-aware parity under retention changes
**Disposition:** held policy/lifecycle evidence, not native re-encoding. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Successor to 228 using an actual independent shared-content store, 640 distinct referenced manifest UUIDs, 21 native actual packs, one real pinned snapshot. Capture native pack/digest membership once, calculate existing geometry and deterministic new-set placement, pick upgrades under the same 5% modeled external protection budget using count-per-extra-byte and logical-byte-weight-per-extra-byte. Then apply actual keep-one history prune and actual snapshot deletion; deep native verification succeeds at each boundary, pack inventory and exact record memberships remain unchanged. Evaluate the previously selected sets against the current live manifest closure (prospective), and compare fresh fit at each epoch. Distinct manifest loss and logical bytes are different objectives, not separate independent root appearances. Existing two-domain tolerance remains exact in every scenario.

| epoch | policy | mean 3-loss manifests | mean logical bytes lost |
|---|---|---:|---:|
| initial 640 roots | baseline | 338.21 | 12.04 MB |
| initial | count / bytes | 175.36 / 192.64 | 8.92 / 8.99 MB |
| after prune 480 roots | baseline | 259.14 | 9.16 MB |
| prune | frozen count / refit count | 146.50 / 134.71 | 7.56 / 6.93 MB |
| prune | frozen bytes / refit bytes | 160.07 / 137.71 | 7.61 / 6.41 MB |
| after snapshot deletion 320 roots | baseline | 174.39 | 6.04 MB |
| snapshot deletion | frozen count / refit count | 93.57 / 76.21 | 4.77 / 3.94 MB |
| snapshot deletion | frozen bytes / refit bytes | 102.79 / 143.79 | 4.81 / 3.11 MB |

Six upgrades at 1.72 MB modeled extra allocation (final byte-weight fit 1.79 MB under same bound). After prune, one or two initially upgraded packs have no live references. Relative to frozen choice, refit count would change 2 packs touching 2.66 MB source packs after prune and4 touching5.32 MB after snapshot delete. Byte-weight refit changes4 touching5.32 MB and8 touching10.36 MB respectively. This is exact source pack bytes implicated, not a measured re-encode/transfer cost. Final byte objective trades more lost manifests for fewer lost bytes; worst-case count and byte weight also differ. Four-loss severity retained as additional diagnostic (count refit final257.74 vs frozen268.14, byte refit283.97 vs frozen271.34; mean lost bytes10.01 vs11.14 MB for latter). No native protection state rewritten.

Recommendation: a stable prospective class policy needs explicit operator objective, minimum time-in-class / churn bound, marginal closure-loss gain relative to actual re-encoding and repair cost, and accounting when an upgraded pack loses all live references. Raw density or byte count is insufficient in shared closure graphs; no unconditional automatic default. Same-device logical geometry only, no annual durability inference. No weakening of configured minimum parity.

Reproduce with exact owner, this test plus helper/reference 228 and seal199 fixture, Go1.27 GOMAXPROCS=2: `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_prot228_test.go zeros3_backlog_prot231_test.go -run '^TestBacklogProt231Prospective$' -v`. Actual native prune/snapshot deletion and every scenario passed.
