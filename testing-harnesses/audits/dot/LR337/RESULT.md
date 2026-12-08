# LR337: isolate grouping from choosing more deltas
**Layout alone has a genuine storage win; planner coupling is cohort-dependent.** Two interleaved rounds passed across stock, same-graph regroup and regroup plus replanning for all three pinned F25 corpora. All 648 signed reopen ranges, 1,554 before-prune whole-object/current-history reads, 786 after-prune survivor reads and 36 deep verifications passed. A total of 768 historical versions were actually pruned. The stock and same-graph record digests matched exactly in all six comparisons. No protected-branch, format or default change.

| Corpus | Native allocated bytes after prune (stock / same graph / replan) | Before-prune signed 4 KiB median, per-round range (stock / same graph / replan) |
|---|---:|---:|
| TypeBox | 425,984 / 409,600 / 413,696 | 554–745 / 624–626 / 821–933 µs |
| Vue runtime core | 499,712 / 393,216 / 278,528 | 1,272–1,476 / 1,323–1,413 / 1,186–1,344 µs |
| SPDX compressed negative control | 2,637,824 / 2,637,824 / 2,637,824 | 376–390 / 404–437 / 403–429 µs |

TypeBox replanning increased deltas from 5 to 100; it saved 6.3–7.1% on top of layout before prune, but became 4 KiB larger than layout-only after it. Even reopening (which clears engine/HTTP state but not the host file cache), both replanned rounds were slower than both stock rounds before and after prune. The layout-only before-prune p50 stayed within the stock bracket. Vue retained a larger benefit from both steps: 21.3% less after prune from layout alone, 44.3% below stock with replanning. Its timing brackets are too limited for a general speed claim, although its first-read medians did not show the TypeBox penalty. SPDX, with no delta records, stayed identical in physical size.

Plan-cache allocation is separately reported and can exceed the retained object store here; it is disposable. These are ext4/in-process signed reads, not media-cold, WAN, or broad tail certification. No recommendation to turn on the format fence globally. For an opt-in migration where backwards-read compatibility is understood, separate same-graph placement from replanning and evaluate the retention and first-read tradeoff on the user's corpus before allowing the planner to buy more deltas.
