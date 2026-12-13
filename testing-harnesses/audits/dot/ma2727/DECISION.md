# Whole verification attribution, fixed before reading the new timings

Use per-worker paired medians against the sealed stock binary. A candidate
does not clear the whole-command gate if any lane is over 5% worse in CPU
or over 8% worse in elapsed time and loses at least six of its eight pairs
on that metric. Treat numbers measured by the extra diagnostic as
single-run evidence about memory/GC, not a timing estimate.

The four arms separate the planner from the result-buffer change:
stock, planner-only, first full bundle, and the same bundle with
the incumbent serial reader restored. If planner-only clears the
gate but the original bundle does not, do not attribute the loss to
the planner. If both still lose on serial, do not claim the
parallel-only version fixes that path. Select a same-format memory
improvement only after relevant correctness checks; keep any failing
arm as research evidence, not an adopted default.
