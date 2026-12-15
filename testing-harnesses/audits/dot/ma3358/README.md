# MA3358: composed DF103 prune writer and narrow selector

Standalone DF103 engine `36540409400a7caaf21b39690a642dabdaa050ad`.
Start from the pristine DF103 owner, compose the MA3343
stream/memo pair, MA3345 fully protected shortcut and MA3331
small purge witness, then stamp once. No ordered or count-only
planner is included in this patch.

The native two-key, 160-version fixture produced no frames
when fully protected, then eight durable sparse frames.
Current bytes and ordered 156-version histories survived
reopen. Nine focused ordinary/race groups passed, including
checkpoint crashes, precise purge, programs across prune and
snapshot survival. Both Linux builds and exact inverse passed.

Use this instead of stacking the separate stamped prune
patches. Earlier prices apply to individual pieces or previous
owners, not to this combined DF103 image.
