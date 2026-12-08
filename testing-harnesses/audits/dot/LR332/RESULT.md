# LR332: actual native prune changes the dictionary verdict

Recreated LR330's real changed-version stores on pinned closed DF55, deep optimize/cold repack, then a native keep-zero history prune and one cold repack per corpus. Ext4 owned scratch. Exactly 70 curl / 12 nginx / 25 jq history records removed; 214 pre-prune current/history reads and 107 post-prune current reads matched. All six native deep verification proofs clean; post-prune history lists empty. No runtime dictionary prototype applied.

| Corpus | Native root payload before → after | Native allocated pack bytes before → after | LR331 mixed dictionary modeled survivors |
|---|---:|---:|---:|
| curl | 274,268 → **177,268** | 360,448 → 249,856 | 210,329 |
| nginx | 74,354 → **47,500** | 102,400 → 61,440 | 50,186 |
| jq | 130,522 → **100,309** | 184,320 → 126,976 | 111,696 |

Every mixed model now costs more than the **actual native encoded root** survivors (about +18.7%, +5.7%, +11.4%), despite attractive pre-prune savings. In an illustrative two-phase byte-time model ignoring migration/read overhead, history would need to occupy roughly 54%, 22% and 68% of the lifetime respectively for the static mixed model to beat these native payload prices. These are not whole-store rates or real retention distributions.

This rules out unconditional lifetime storage savings. Pruning only some keys or rebuilding components on expiry could change the result, but requires a verified overlap/ownership inventory, actual read/write prices, and tested disposal; not a reason to enable a format. Report the conditional holdout benefit and the actual post-prune loss together.
