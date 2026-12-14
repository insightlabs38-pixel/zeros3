# MA3291: Avoid building a private memo for a one-piece full pin proof

MA3279 found that planner allocation accounts for only about 3.7%
of the full deep-proof phase on 4,096 tiny durable pins. MA3289's
sample points at per-proof piece memo creation inside keepPiece.
For an already freshly resolved top-level pin whose sole piece
equals the declared body size and fits one normal scan read, test
reading the piece through production verification and hashing it
directly. No reuse of a stale authority record and no skipped body
digest/length comparison. Wider pins, mismatches, delta and other
records take the existing proof path.

Compare native actual stored pins and a real delta control with
the same approved fixture. For incorrect or missing bytes require
the exact existing diagnoses. Workload is a lab toggle, not a
production default or public tuning knob.
