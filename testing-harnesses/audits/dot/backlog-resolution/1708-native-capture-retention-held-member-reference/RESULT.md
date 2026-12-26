# Capture retention and held members

Exact DF207 native reference passed. In a disposable application capture containing two snapshots, a normal open reader held the second member. Pruning to the newest capture returned Captures=0, Snapshots=1, Kept=1; the retained old capture's first member was already missing. Releasing the reader and retrying retired the old capture and remaining snapshot; the newest capture remained exact and deep verification passed.

This establishes a retained-record lifetime correctness gap, not a production fix. See NATIVE_DESIGN.md for record-first durable cleanup and coordinated-lifetime alternatives. A preflight without a reservation is not sufficient.
