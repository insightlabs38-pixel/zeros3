# MA3732: live checkpoint remained warm across descriptor hints

Normal (6,266,213 B, 1,530 pages) and race (600,499 B, 147 pages)
adopted the exact real checkpoint on the same inode as a second descriptor.
No matching file mapping was visible in the engine process before probes.
After waiting on namespace background work, same-FD, independently opened
FD and Python child hints all returned success. Every page remained
resident, and device read_bytes stayed zero, both for the exact history
plan and a direct buffered integrity-checked file read.

The owned full plan kept 256 checked app page reads in normal and 32 in
race. Neither results nor journal bytes changed. MA3730's independent
owned-copy control does evict and record device bytes, so these receipts
do not establish a cold engine lane or justify estimating device savings
from application checked pages. No change to open verification or hints.
