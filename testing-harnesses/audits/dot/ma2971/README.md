# MA2971 · Qualified exact stats-walk continuation

Standalone on the pinned integrated DF92/93 owner. If an entry
vanishes between directory enumeration and its metadata read,
omit that entry and continue. Previously, ENOENT from Info
aborted the whole walk and the top-level filter silently accepted
partial counters. Other filesystem errors still propagate.

Independent clean regressions cover the later file in the same
directory and in a later nested directory, with exact byte and
unreachable totals. The test schedules removal through the
ordinary classification callback, not a production test hook.
All 11 focused groups passed normally and under race, including
the integrated DF92/93 oracle, stats/verify during writes, and
missing-chunk verification. Exact reapply, unchanged producer
closures, and Linux amd64/arm64 builds passed.

Artifact: `sealed-df9293-walk-vanished-entry.patch`. This is a
standalone source-stamped patch. Preserve one generated stamp if
combining it with the separately qualified audit portfolio.
