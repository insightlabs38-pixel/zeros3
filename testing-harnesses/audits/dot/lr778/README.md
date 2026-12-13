# LR778: price a warm identity gate under workload shifts

Compare always-full, always-project, and project only
after two prior waves at 85% or more unchanged. The
offline chooser is an unavailable lower bound. These
are synthetic regimes using measured CMake descriptor
sizes plus assumed bandwidth and latency; there is no
fitted workload distribution or CPU overlap model.

Front-loading projection is poor during an initial
migration or alternating high-change waves. History can
miss a steady 80%-unchanged workload where projection
would help, and a sudden change can waste a phase after
warm waves. Keep the default full fetch until actual
signed trials demonstrate a useful opt-in cohort; it
still needs exact chunk counts and publication identity
from the same preflight as LR777.

For example, at a modeled 1 Gbit/s and 20 ms per phase,
the warm-up sequence favors the history rule over
always-project (489 vs 521 ms); alternating all-match and
all-changed gives the opposite ordering (579 vs 538 ms).
No fixed history gate dominates even this small study.
