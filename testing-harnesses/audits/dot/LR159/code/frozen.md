# LR159 one-block disposable cache pilot
Use authentic cache frames from two completed frozen development studies;
deduplicate equal kind/content across them so duplicate historical
receipts aren't independent. Compare native pooled deflate, fixed
stored <=512 bytes, stored when raw+known overhead fits one 4 KiB
allocation, and duplicate pooled control. Validate existing frame
reader, CRC, and exact raw bytes. Separate cumulative frame bytes
from native ext4 st_blocks; accept no extra allocated blocks.
Time corpus encoding/decoding without filesystem I/O as separate
mechanisms. New policy remains a prototype pending focused native
optimizer admission and version/compatibility checks.
