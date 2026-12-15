# MA3388: separate test of checkpoint debt arriving while a build is busy

Pause one background checkpoint after its snapshot is captured, run
ordinary writes/prunes, and go quiet before letting it finish. A debt
check that was suppressed while the worker was busy may never run
again. Compare a post-success debt recheck using the new checkpoint's
price; preserve close, retry, failed build and namespace rules. This
is an independent question from MPU-only trigger coverage. Small
debt floor improves determinism, not an estimate at the default.

## Result
Stock missed the follow-through once writes stopped before a paused
generation finished: 123,027 B remained in the ordinary run and
117,936 B under race. The post-success check left zero in both,
with exact independent full replay on the same fixture semantics.
The experiment forces the interleaving and uses an 8 KiB floor.
It does not establish foreground latency or extra generation cost
under sustained writes. Keep separate from the MPU trigger; read
LR917 for explicit extra checkpoint service and hold adoption until
failure, shutdown and stream-pressure constraints are qualified.
