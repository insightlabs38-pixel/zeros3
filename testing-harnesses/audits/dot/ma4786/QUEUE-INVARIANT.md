# Completion is per submitted group, not per mutated key

On immutable DF123/124, submitRootCommits allocates a leader/waiter
for the first root and only waits there. rootGroupCut explicitly
cannot cut in the middle of those roots; it accepts the entire
first submission even when it exceeds the ordinary byte cap.
The leader assigns all results, including its shared failure
outcome, before closing any completion. A later queued submission
gets the next lead signal after those completions.

[Queue model](queue-model.js) independently explores 352,620
weighted group/cap/success-or-failure cases (719,680 cut groups)
and an oversized padded 1,000-member first submission. It checks
indivisibility and the ordering/visibility premise; removing
notifications never awaited by callers does not change the modeled
wake sequence. It deliberately does not simulate dynamic reads,
Go synchronization, crashes or the whole commit engine. The
[MA4786 native lane](PLAN.md) checks those affected paths.
