# LR1140: a block-alignment cliff in packed tiny repair manifests

Use the MA4614/4616 real native raw envelope: a 311-byte tiny manifest,
68 bytes per record/index entry and 80 fixed bytes per pack. This
calculates the observed 6,144-byte 16-record pack, 24,576 allocated bytes
for each 64-record pack, and 389,120 bytes for the full packed fixture.
Price 1–1,024 fixed group widths with 4 KiB rounding, including the
short final group, then use the exact uniform-survivor expectation.

Ten rows fit in one 4 KiB allocation, eleven do not. With 1,024 tiny
rows, the model places 10-wide at 421,888 bytes over 103 files versus
393,216 bytes in 16 64-wide files. After 16 uniform survivors it
expects ~61 KB versus ~254 KB respectively. At a tighter 410 KiB
initial limit, width 21 is the best for that objective in this
restricted search (~113 KB expected retained). Neither number prices
fsync, inode or directory overhead, read lookup, rewrites, or real
correlation. Looser slot limits trade initial bytes and file count
against survivor loss; the output retains all objectives separately.

[ByteTier §4](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf)
motivates making padding an explicit part of the cost. Its alignment
policy works on separate EC pools and is not borrowed here. Replay
with `node frontier.js`; the candidate widths go to native ext4 checks
in MA4646. No packing default is inferred.

After the native MA4646 cliff, \`node format-budget.js\` reproduced both
legacy-header-on-v2 cap controls. The exact v2 model predicts 2.523 MB
with a hard 4 KiB cap plus oversized singletons on the mixed fixture,
versus 1.683 MB if those oversized rows can use their pre-paid second
block for following tiny records. Both are hypothetical policies;
the format-aware native follow-up tests them along with an 8 KiB cap.
