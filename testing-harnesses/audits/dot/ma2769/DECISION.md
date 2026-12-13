# Disentangle reload timing from host variation

Reuse precisely the MA2764 executable and correctness fixture.
Re-run stock, combined, and an explicit stock placebo. "placebo"
activates neither diagnostic switch. Twelve pairs in each of the
tiny, wide, and default-target lanes, rotating order so every arm
occupies every slot equally. Exact file/roster digest on every run.

Prefer the smallest helpful change. Require the combined allocation
ratio <=0.85 on every lane. Reject recommendation if either a
repeatable CPU or elapsed loss above 10% occurs in at least nine
paired rounds while stock-placebo does not show an equivalent
effect. Report the placebo ratios and avoid a general speed claim
if timing variance overwhelms signal. No native rebuild here.
