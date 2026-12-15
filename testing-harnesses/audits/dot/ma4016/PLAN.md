# MA4016: budget decoded ZN7 windows between reader pieces

MA4002 measures a real signed request benefit from carrying
verified windows across pieces, but retaining every decoded
window up to 16 MiB is not required. Compare no shared state,
16 MiB, and 128/256/512 KiB per-body carry budgets. Trim only
between fully joined pieces, not within a piece, preserving normal
decoder behavior, raw base verification and request isolation.
Separate residency before each trim from carry-over; measure actual
decode and read counts, allocations, elapsed, and signed equality.
Include a four-request concurrency control in ordinary/race.
