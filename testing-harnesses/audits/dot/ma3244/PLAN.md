# MA3244: Fuse cold detached identity capture with timestamp construction

MA3239 made the detached mutation view exact without owning upload
bodies, but cold cost still builds a 40-byte row array and then
replaces it with compact time offsets. Try one compact arena build
directly from the lock-bounded identity snapshot, with the proven
single-bucket temporary sizing hint. Keep the same base byte budget,
canonical ISO strings, bounded delta, stale-publication guard and
read-only stock fallback. Compare the entire cold/48-page churn
trace, keeping duplicate control noise visible. No production wiring.
