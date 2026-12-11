# MA1256: contend with the actual Verify maintenance entry point

The work-conserving result used explicit whole-pack scanner workers.
Replace them with the ordinary deep Verify operation, using the same
authenticated fixture and signed range peer. Compare its exact full
verification receipt to a separate stock reference, never weakening
verification. Isolate whether the scan marker covers enough of the
real maintenance critical path, and whether a reserve helps with
8 configured verify workers at 3/12 ms and background-only. Keep the
ready-queue prototype test-only if gains do not carry over.
