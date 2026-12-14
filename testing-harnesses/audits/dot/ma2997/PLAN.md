# MA2997 · Factor repeated manifest scoring after verification

Compare MA2996 direct counting with wide-list weighting. Allocate
a weight array only after a verified hit list of at least eight
positions is observed. Add one weight per new root identity
rather than one per hit; keep the existing exact alias fallback.
Multipart lists, narrow lists and nonmatching roots stay on the
direct path. Every manifest is opened and verified exactly as
before. Use the same signed layout matrix and duplicate-root
oracle; evaluate against MA2996 and its paired A/A, not the old
sort baseline. Do not infer relative serving latency from model.
