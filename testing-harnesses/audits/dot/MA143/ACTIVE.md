# MA143 active: reuse source-pack readers during staging

MA142 verified destination copies with worker-owned readers. Staging's source side still takes only a digest in its usual read callback. Test an optional handle-aware callback for real pack carry sources, preserving default loose writers, record order, authenticated checks and the existing private raw-defer proof. The parallel-only candidate owns each reader within one worker/window; the second also holds a private reader during dictionary sampling and serial staging. Never share a handle among workers or carry one across a pack snapshot change.

Trace real source pack opens and compare one, grouped and alternating shapes, normal verified reads, the private raw path and serial dictionary staging. A corruption control verifies that no ordinary read returns bad bytes and the private raw copy fails before publication when verified as a staged pack. Normal repackage, remote and crash checks will follow before selection.
