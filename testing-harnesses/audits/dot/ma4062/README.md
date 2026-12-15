# Resume the CLR class-index experiment

The first attempt was stopped by Go before any test ran because
the experimental test file retained an unused formatting import.
Remove that import only. Resume this exact stage via the
append-only queue; candidate code, checks and all completed
independent stages stay unchanged.
