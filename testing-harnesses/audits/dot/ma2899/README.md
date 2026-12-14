# MA2899 · Qualified bounded scratch for physical authority reclaim

Independent patch against closed DF91, or incremental patch atop
the exact MA2889 reservation. Do not apply both. Reuse one read
buffer only for sealed victims at most 8 MiB and at most half
live by bytes. Copy kept frames to a private owned arena; other
groups retain stock reading. Durability and checksum scans stay
unchanged. No format or victim-threshold change.

MA2893 on actual 24,000-pin ext4 stores found 15.8% less paired
allocation (7/7) and 13.7% less wall (6/7), not a general throughput
claim. This clean patch reproduced three compactions, 4,710,511
reported reclaimed bytes and 230,400 copied bytes, the same group
tree, and 48 exact signed survivor reads each in normal and race
runs. Seven focused groups, producer identity, and both Linux
builds passed. Reproduce with `bash ma2899/run.sh`.
