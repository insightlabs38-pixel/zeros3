# MA4786: clean DeleteObjects allocation candidate

Apply the independently measured completion-channel reduction,
contiguous request storage and output sizing as one fresh DF123/124
stamp. One completion is enough per submission: rootGroupCut
never splits a submission, and all request results are populated
before the release loop. Keep individual error outcomes, root
commit ordering, quiet and mixed-version bodies, complete fsync
and journal semantics. Verify concurrent signed deletes plus
restart, existing bucket/version/history checks, queue cuts,
panic/failure and group-commit cases; ordinary/race, focused
retire-all, both Linux builds and exact inverse.
