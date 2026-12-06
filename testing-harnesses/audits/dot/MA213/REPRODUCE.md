# Reproduce MA213
Restore MA211 selected sources via ../RECENT_DF45.md. Copy the code
padding and generator tests to *_test.go with the root fixture file and
compile ma213.test using Go 1.27. In a separate scratch directory,
compile MA212 fill-preview test binary for the fixture generator only.
Use MA213 code/run.sh with the prior scratch root paths adjusted; it
clones the LR137 16,384-object seed across three edit profiles, retains
each final journal, and publishes only to fresh ext4 test clones.
Never use a live store. Observer holds an old native generation across
atomic scratch replacement and compares old/current native views.
Recheck all three padding limits with GOMAXPROCS 1 and 4 for the extra
geometry/assertion lane in raw/qualification.tar.gz.
