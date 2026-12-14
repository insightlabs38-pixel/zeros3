# MA3086 · Signed real-delete timing with fresh roots per arm

MA3081 removed ~999 allocation events for a 1,000-member completion,
but the existing-object timing had only one signed DELETE per paired
arm and was noisy. Retest the current queue, signal-only, and signal
plus packed request roster against unchanged A/A using fresh real
objects of identical sizes and equivalent preallocated bucket names.
Separate split durability and publication units; preserve identical
response bytes, physical journal sequence advances and reopened
history. Keep setup, checks and GC outside timed requests.
