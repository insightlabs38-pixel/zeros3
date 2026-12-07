Incumbent evaluated: raw zeros3.go SHA-256
45f1fc204c400b7c0aa796a0c8261c1aba7968424dc144f8b790c9e9986ea612
(MA304 on closed DF47). No patch. Copy code/lr176_pressure_test.go.

    go test -v -count=1 -run '^TestLR176NativeDiskPressure$' zeros3.go lr176_pressure_test.go

Go 1.27, GOMAXPROCS=2, CPUs 5,6, ext4. Each regime makes 2,816 deterministic
attempts. Modes: 0 unique one-slot objects; 1 repeat uneven objects, pseudo-random
slots; 2 a single sequential object; 3 unique objects with reopen at 1,408.
In LR176_EVENT rows last fields are registered count before the put and
number of registered victims. In LR176_SUMMARY rows after case fields:
evictions, bursts, largest, writes, skips, physical bytes, accounted bytes,
files, untracked victims, eligible-burst proxy, histogram counts.
Validate old survivors for mode 3 by subtracting all victims before 1,408
and untracked victims after it from 1,408. No old objects are requested after
reopen in this lane. No remote provider or production trace used.
