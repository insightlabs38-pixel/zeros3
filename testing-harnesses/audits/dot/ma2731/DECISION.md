# Parallel buffer alone, fixed before testing

Isolate the result buffer on the sealed stock engine and restore the
incumbent serial path. Use six paired rounds in each local worker/lane
combination, including unmodified libarchive member bytes as a new holdout.
A lane fails the time gate if CPU is over 5% or wall time over 8% slower
on paired medians and five of six pairs are worse on that metric.
Keep the incumbent if any lane fails or reports differ. Passing does
not establish a uniform speedup: the reason to consider the buffer is
its bounded memory when each read serves one reference.
