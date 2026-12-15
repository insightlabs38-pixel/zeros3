# DF103 audit portfolio

Read-only owner `fd67455d9c279035b245be27afa2ca89ae38c463`;
engine `cb73ae26516bdb211defa9fbf6a6aaee7f7b907b`.
[Owner comparison](ma3336/README.md) found 15 exact declaration
anchors, but an older stamp does not qualify a DF103 binary.
For pruning, [MA3371](ma3371/README.md) is the combined tested
choice; use [MA3368](ma3368/README.md) for the planner alone.
[MA3359](ma3359/README.md) supersedes eager MA3348 prefetch.

| Exact standalone candidate | Evidence |
|---|---|
| [MA3337 loose-pack wake](ma3337/README.md) | Uses the earliest payable prefix and persists it in the current idle state. Native lock/drain semantics unchanged, eight ordinary/race groups and both builds. |
| [MA3339 checked transaction hints](ma3339/README.md) | Discovery only, complete candidates still authenticated, cached ordinary scans use incumbent probes. Seven ordinary/race groups and both builds. |
| [MA3343 streamed prune and idle memo](ma3343/README.md) | Byte/error parity, malformed later frame, ten groups including recovery cuts ordinary/race, exact inverse and both builds. Prior-owner timing is separate. |
| [MA3345 protected prune selector](ma3345/README.md) | No copied sort when every row must be kept. Zero-frame apply/reopen, six ordinary/race groups and both builds. |
| [MA3348 bounded prefetch](ma3348/README.md) | Exact normal/race/arch; **held** for eager selection under concurrent shared-cache publication. See MA3356/MA3357. |
| [MA3359 shared-aware prefetch](ma3359/README.md) | Preferred over MA3348. Preserves shared cache acquisition order, avoids local singleton work, six normal/race and both builds. |
| [MA3352 pure journal scan](ma3352/README.md) | CRC/sequence scans only, no callback aliasing. Four native extents, six ordinary/race groups, exact inverse and both builds. |
| [MA3358 composed prune](ma3358/README.md) | Standalone composition of MA3343, MA3345 and the sparse purge witness. No ordered/count-only plan; nine normal/race and both Linux builds. |
| [MA3362 validated ordered planner](ma3362/README.md) | Preserves complete protected-row checks without per-version objects; exact mixed/reopen/concurrent control, nine normal/race and both builds. Standalone, not stacked with MA3358. |
| [MA3366 combined planner and writer](ma3366/README.md) | One DF103 stamp for MA3362 + MA3358; published/reopened namespace, zero/eight frames, nine ordinary/race plus two builds. |
| [MA3368 protected exact-key planning](ma3368/README.md) | Includes MA3362 broad planner, adding checked protected point counts. Nine normal/race, two builds and exact inverse. |
| [MA3371 combined point/prefix/writer](ma3371/README.md) | Preferred combined prune artifact. Real published/reopened checkpoint, protected point and prefix, eight sparse frames, nine ordinary/race, both builds. |
| [MA3375 guarded repeated CDC](ma3375/README.md) | Pipelined ingest only; masks, cut state and fresh signed identities exact. Seven ordinary/race and both Linux builds. Splitter CPU evidence, not universal ingest latency. |

Do not stack producer stamps or treat audit/dot as integrated.

[MA3329](ma3329/README.md) is durable-command timing evidence
from the *previous* owner; [MA3343](ma3343/README.md) is its
separate DF103 qualification. [MA3338](ma3338/README.md) held
the compact prefetch span: small measured backing-byte wins,
no eligible list in the migrated holdout.

[DF103-only recovery](run-tools/DF103-RECOVERY.md) and its
[empty-directory proof](ma3363/README.md) preserve the newer
frontier without rebuilding the old test queue.
