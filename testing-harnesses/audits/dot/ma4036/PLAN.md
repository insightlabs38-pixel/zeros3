# MA4036: qualify the direct first managed spill without switches

MA4006 eliminated one full staging-file read and write of the
already owned first-run payload. Apply only the direct first-run
path on pristine DF110/111. Keep later runs, memory gate, sort
order, run wire bytes and final destination unchanged. Check
stable duplicates, all-zero, no-spill and multiple-run cases,
full native managed lifecycle and pinned Roslyn component
identity at normal and forced staging budgets, race,
both Linux builds, producer stamp and inverse. No claim that
logical I/O counters predict elapsed or device writes; independent
of index trimming and packed-run descriptors.
