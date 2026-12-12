# LR669: new-path coverage check for cross-release ranking
The LR666 archive selection has enough changing same paths but turned out
to be insufficient for first-seen files. After excluding previously seen
names and exact previous content, the 4–250 KB panel had 0 curl, 0 nginx and
2 zstd objects. Neither zstd object selected a delta under either shortlist;
the common independent compression foil was smaller.

This is a coverage failure, not evidence against historical priority on
new paths. Next build a more widely spaced authenticated public release
panel rather than relaxing the exact dedup or newly seen criteria.
