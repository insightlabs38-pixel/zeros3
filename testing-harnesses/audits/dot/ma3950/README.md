# MA3950: real near-floor rewrite reversal

Apply stock and the experimental exact mask to real ext4 packs,
while the existing statfs seam presents fixed headroom to the hot
tier's stage guard. All writes, physical block accounting, deletes,
reopen and deep verification were real; no shared disk was filled.
Ten ordinary and ten race pairs matched the same outcomes.

At 152 KiB source budget and 24 KiB allowed staging, one geometry
left 446,680 B in stock versus 479,720 B with the exact mask:
**33,040 B more pack bytes, 32 KiB more allocated ext4 space.**
It copied 8,340 B versus 16,600 B, but gave up more reclaim than it
saved in writes. At 32/48 KiB headroom, the mask left an extra
24,780 B each. There were six logical ties and one win (8,260 B)
under abundant headroom. Reopened live data and verification all
matched. This reproduces LR955's worst same-geometry warning
through the real space gate.

This is a promotion blocker for the experimental mask, not a
stock regression. MA3964 tests a conservative guard that preserves
stock whenever stock itself hits the space floor and rechecks
stock if the candidate's later check sees new pressure. Do not
drop the live guard or call the bounded selector a default win.
