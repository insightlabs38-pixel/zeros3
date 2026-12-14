# MA2952 · Final tested DF91 authority performance portfolio

One source stamp on exact closed DF91. Combine MA2946's grouped
authority, strict zero-current reclaim, wide-roster, Copy/Restore
and Repack proof changes with MA2950's compact completed-node state
and MA2951's incremental legacy retirement and read scratch.
No new store format. Held ideas (fixed path stack, negative
filtering, and speculative liveness predictions) stay out.

Each normal and race phase passed 13 focused groups and 464 signed
byte checks: 60 reclaim, 120 reachability and aliases, 48 legacy
read scratch, 96 abrupt legacy recovery, 44 Copy/Restore, 24
three-level delta Copy/Restore with concurrent authority publication,
and 72 raw/blocked Repack. Both Linux builds passed and verified
producer closures stayed unchanged.

Use this full patch rather than stacking standalones. The
independent timings do not add together. MA2953 measures genuine
whole Repack against the already qualified MA2931 baseline with
both binaries built against the same pinned test suite.
Reproduce with `bash ma2952/run.sh`.
