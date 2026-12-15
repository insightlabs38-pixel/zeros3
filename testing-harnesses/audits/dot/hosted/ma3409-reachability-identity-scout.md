# MA3409 scout: keep binary object identity typed across reachability

Read-only baseline b82b981af56f90bbc8201e3eb055948b738b2ffa.
DF104 removed most manifest text from reachability, but analyzeManifest
still expands a binary object digest to 64-character hex. Authority
observation, whole-object proof and several live-graph paths decode it
again. Representation matching instead compares exact canonical text.
This is a code observation, not a CPU attribution: MA3401 profiles
shared reopen, not reachability visits.

A candidate can use one tagged owned object-identity value, storing
32 raw digest bytes for binary manifests and exactly the original text
for legacy manifests. First prove compact versus text backing cost,
then price peak mark-memo charge, actual scan CPU and retained memory.
Do not keep a borrowed view into the whole manifest: the old memo
does not retain the manifest payload.

Important controls: legacy uppercase handling differs between decode
and exact-text representation equality; an absent digest is not an
all-zero digest; structural error text must survive; callbacks and
existing tests that replace verdict identity must retain their coverage.
Do not conditionalize the optimization on a momentary lack of authority
or representation roots: publication can change during an online mark.
Test stats, GC verification, direct graph deltas, whole-object proof
and mixed binary/legacy input independently. No patch or default yet.
