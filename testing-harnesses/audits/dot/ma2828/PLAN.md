# MA2828: compare tier-local list scan with guarded physical retirement

MA2826 established that hashing every descriptor can be a serious loss
on small retirement plans. Compare scanning descriptors once against
tiny per-tier ID lists, keeping the direct search for very small work
and the indexed search behind an effective-target threshold. A mostly-hot
holdout reduces the benefit of rejecting by tier. Add a crossover lane
between 8 and 32 planned targets. Benchmark all four arms with the same
binary and matched pairs, and verify exact bitmap outcomes and retire
state before pricing each trial. No change to publication order or store
lock structure, and no assumed lock-time win from CPU alone.
