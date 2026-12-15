# MA3351: checkpoint a finished phase even when the stage is unfinished

One completed focused test log and its command/input fingerprint
can move to a fresh workspace without the failed race attempt.
The exact existing runner reused the focus phase, reran race
alone, and ignored an intentionally modified log. The collector
prints only intact focus/race pairs from named unfinished audit
stages; whole completed stages still publish their normal
completion markers separately.

Archive both files together. Restoring them does not bypass the
runner's original command/input fingerprint check. Do not use
this procedure for build logs whose executable must be rebuilt
after filesystem loss.
