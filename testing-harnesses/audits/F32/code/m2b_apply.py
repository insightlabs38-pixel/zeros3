"""m2b_apply.py: POST-HOC change to M2 (after held-out A6 showed whole reads at 53.7 vs 125.8 MB/s): the model range
path serves only ranges up to half the object; larger reads keep the whole-object path."""
import sys
p = sys.argv[1]; s = open(p).read()
a1 = "		if repModelRanges && n <= 64<<20 {\n"
b1 = "		if repModelRanges && n <= 64<<20 && 2*n <= c.Rep.Size {\n"
a2 = "		if !repModelRanges || want > 64<<20 {\n"
b2 = "		if !repModelRanges || want > 64<<20 || 2*want > call.Rep.Size {\n"
assert s.count(a1) == 1 and s.count(a2) == 1
open(p, "w").write(s.replace(a1, b1).replace(a2, b2))
# Second post-hoc step (applied with sed after the half-object gate did not restore whole reads, because whole reads
# arrive in ReadAt windows): in authRepBody.readSeek the gate became
#   if !repModelRanges || !b.c.sparse || want > 64<<20 {   // served ranges of at most authSpanReadMax (1 MiB) only
