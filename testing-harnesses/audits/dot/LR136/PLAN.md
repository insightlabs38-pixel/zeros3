# LR136: Recovery benefits versus snapshot rewrite cost
Replay windows are not replay work. Start from genuine 4096-object published
V4 checkpoints on both J1 and J2. Keep the same exact puts per workload
and seed, compare stock with 64/256 KiB budgets and a generation-size-aware
policy, at eight intermediate opens. Separate time and heap per restart,
mutation time, checkpoint generation bytes and checkpoint elapsed time.
Sample hot, mixed and distinct cases individually. Verify the adopted
checkpoint, final cursor and payloads; do not weaken the journal prefix
or generation proof and do not change any on-disk code. Quote only true
logical checkpoint file bytes and an explicit restart-frequency model.
