# MA3047 · Exact loser cutoff and append sizing for delta frames

DF94 identified trial DEFLATE as 18% of the dev CPU. Test a strict encoded-output cutoff: once a trial emits at least the incumbent's payload length it cannot win, including ties. Preserve winners byte for byte and reset pooled writers after abort. Separately test one final envelope reservation after exact lengths exist. Preserve envelope bytes, references, and copy layout across real archive payloads, incompressible and late-compressing controls, small frames and wide raw cases. Neither variant changes candidate selection; require independent timing and allocation results.

Predeclared follow-up gate: the cutoff needs at least 5% paired CPU
savings in both incompressible wide archives and no repeatable >10%
CPU regression on matched controls. Reservation needs at least 10%
lower allocation on both wide loose-material lanes, with the same
CPU guard. Compare against before/after A/A repeats. A passing isolated
arm needs a subsequent whole-optimizer run; a proxy does not qualify it.
Warm the shared level-6 pool between GC and each timed arm.
