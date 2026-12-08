# LR354: keeping only R loose costs little, keeping E loose is expensive on TypeBox

All 48 cells use same-executable MA680 whole optimizer/prune before frames and exact survivor masks. Fsync scratch packed files and native loose remainder, verify every live native frame and reject all retired keys. Bytes below are actual charged ext4 data-file blocks plus packed index, not directory/inode or future payload costs. The after figures include full copy-forward only for exact surviving old keys, not newly planned entries; raw receipts separate output write bytes from steady state.

| Family | Before: all packed / R loose / R+E loose (128 KiB) | After: same order |
|---|---:|---:|
| Babel | 98,304 / 102,400 / 110,592 | 36,864 / 40,960 / 45,056 |
| Svelte | 208,896 / 208,896 / 253,952 | 106,496 / 106,496 / 126,976 |
| TypeBox | 860,160 / 864,256 / 1,421,312 | 344,064 / 348,160 / 651,264 |
| Vue core | 696,320 / 700,416 / 815,104 | 86,016 / 86,016 / 98,304 |

At most one 4 KiB increase to keep R loose in all tested cells. Keeping the mutable E kind loose too adds 303–311 KiB after TypeBox prune, while the increase in the other three 128 KiB lanes is 8–20 KiB. That is not sufficient to justify a new durable protocol by itself, but it identifies where it would pay. Run native equivalence with both choices before recommending a layout.
