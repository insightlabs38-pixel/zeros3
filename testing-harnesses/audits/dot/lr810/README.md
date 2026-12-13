# LR810: measure batched directory barriers on real raw-pack files

36 native ext4 trials used identical already-file-synced and verified
replacement packs. Only the rename/directory-sync/identity-check phase
was timed. Grouping 96 names reduced destination directory sync calls
from 96 to one for hot-only and from 96 to three for mixed tiers.
Median namespace phase fell from 0.909 to 0.669 ms hot and
0.883 to 0.666 ms mixed, faster in all six full-group pairs. All
final pack IDs and payloads matched after reopen.

The isolated saving is about **0.22–0.24 ms per 96 packs** here.
That is not a whole-repack win and does not justify changing the
production publication protocol on this evidence. A process-stop
control left all three original anchors intact and reopened five
visible new packs, but is not a power-cut test. The independent
ordering model checked 102,051 persistence images over 450 schedules,
conditional on file and directory barrier contracts. See SOURCES.md.
