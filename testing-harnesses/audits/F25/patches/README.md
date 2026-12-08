# F25 patches

None. Base would be 8d660e0d (zeros3.go sha256 2be3f56d...4e456001).
F25-I001 needs a new XD frame mode behind a store feature fence, a bounded decoder, fuzzing and planner pricing:
a format change that a single-file patch from one audit campaign should not carry without a DF batch.
F25-I002 is an existing feature; enabling it by default is a policy and compatibility decision, not a code fix.
The lab prototype is code/zeros3_f25lab_test.go.txt (build tag f25lab; copy into a detached 8d660e0d worktree).
