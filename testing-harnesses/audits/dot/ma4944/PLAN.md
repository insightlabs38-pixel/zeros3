# MA4944: pass validated size through the existing root callback

The optional-callback alternative adds work to the no-op validation caller. Test a different one-grammar design: append size to the internal callback passed by direct production callers, with no per-row nil test, no per-entry function extraction and no new typed decoder. Existing unexported callers that need the two-argument API can later be kept behind a compatibility wrapper; the live root and validator callsites must target the sized callback directly.

Compare independent canonical/no-op, mixed ordinary checksum, and totals-only consumers on freshly encoded data. Verify exact last UUID, identical root contributions and errors, exact sum and allocation/CPU/wall normally and under race. This checks callback shape only; a clean patch still needs actual whole-store, reopen and original authority regressions. No production decision from the channel or root cutoff experiments is imported.
