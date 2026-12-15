# MA3366: validated planner and prune writer, one DF103 stamp

Exact standalone DF103 engine `c620dc4ea925e09c2f889e99e3982291b7174c8a`.
Combine the qualified ordered/validated planner (MA3362) with
the streamed prune, protected guard and sparse witness
(MA3358). This contains neither experimental exact-point
nor age-only changes. It does not change the persistent format.

A real published namespace reopened to 320 archived versions.
The protected plan made no frame; the following sparse plan
wrote eight exact frames and both current objects and ordered
retained histories survived reopen. Nine ordinary and race
groups passed, including real checkpoint cuts, precise purge
and snapshot survival. Producer identity, both Linux builds and
the exact patch inverse passed.

Use this standalone bundle if selecting both prune paths.
Do not stack their producer stamps. The component benchmarks
remain separate; no new combined speed claim.
