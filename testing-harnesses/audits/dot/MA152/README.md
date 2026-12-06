# MA152: no second pack-index scan for cold recode planning

Cold-tier planning classified every record, then reopened/reloaded the
directory to check up to eight sampled records. The selected planner reuses
the validated directory and descriptor for that one decision. It still
classifies and samples independently on each planning/apply pass. Calls with
compression disabled, native compression disabled, or a native pack retain
the original route. No sample or proof is carried across publication.

The selected guarded path cut allocation at 8,192 rows from 2.77 MB to
1.39 MB per eligible planning call. Two matched rounds measured 0.66–0.68×
elapsed time; at 2,048 compressible rows, allocation was 789→403 KB and
paired time 0.60–0.62×. Move/recode actions were identical. The no-compression
path retained its old allocation; its noisy first 8,192-row round was
1.13× and the independent rerun 0.98×. No storage savings are claimed.

The experiment also examined the sampling heuristic separately. Uniform-ish
periodic bytes could be screened out even though the actual recoder produced
583 bytes from 65,536 in a constructed control; a noisy-prefix, readable-tail
control also compressed. But in 56 useful held-out windows from real logs,
source and an executable, the prefix already admitted all 56. It also
rejected all six gzip controls. No heuristic or storage-format change follows
from these counterexamples. Standalone descriptor and sparse sampler
alternatives are preserved as controls.
