# MA3388: separate test of checkpoint debt arriving while a build is busy

Pause one background checkpoint after its snapshot is captured, run
ordinary writes/prunes, and go quiet before letting it finish. A debt
check that was suppressed while the worker was busy may never run
again. Compare a post-success debt recheck using the new checkpoint's
price; preserve close, retry, failed build and namespace rules. This
is an independent question from MPU-only trigger coverage. Small
debt floor improves determinism, not an estimate at the default.
