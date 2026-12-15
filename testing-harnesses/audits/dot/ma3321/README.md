# MA3321: Qualify the absent history-prune memo shortcut

The post-prune hook first checks whether a mark memo actually
exists. Absent means there is no list of memo closures to evict.
If present, it still extracts the exact same digests and takes
the original reload, membership, accounting and CAS path.
No change to journal, history or checkpoint bytes.

[MA3315](../ma3315/README.md) priced the avoided allocation:
11.53 MB per 360,000 selected removals with no memo, isolated
from filesystem work. This clean patch deliberately excludes
the slower non-nil overlap shortcuts.
Normal/race each passed eight exact groups, including active
memo eviction, checkpoint and crash cuts, shared snapshot
roots and precise cache purge. Both Linux builds passed.

Owner engine `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`,
stamped engine `4a9835abc74cf230aa23762266fb19090a8393ab`.
Use [forward](sealed-df99100-absent-history-prune-memo.patch) or
[inverse](reverse-df99100-absent-history-prune-memo.patch) only
on their exact source. [Normal](raw/focus.log) · [Race](raw/race.log) · [Builds](raw/build-artifacts.txt)
