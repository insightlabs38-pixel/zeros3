# LR92: keep the cold encoder's existing histogram gate

Neither a bounded repeat detector nor a half-window test saved any bytes
over the native codec across 50 frozen held-out record windows (5.68 MB).
Forcing every block into native encoding also left its total 1,719,563
stored bytes unchanged. Related work motivated checking actual LZ matches,
not interpreting order-zero entropy as a universal predictor.

The first real set contained few rejected blocks, so we screened a
separate high-entropy-only challenge before looking at compressed
outcomes: 21 WOFF2 and 32 PDF windows. Across 3,473,408 logical bytes,
both cheap gates again saved zero. Forcing all 53 blocks saved 1,214 B
(0.035% of stock bytes) while increasing total encode time from
24–30 ms to 721–811 ms across four repeats. Three half-window rescues
added native work but no bytes saved. All outputs restored exactly.

At the earlier pack-admission layer, the 16 KiB prefix screened all 46
useful held-out records. In the high-entropy challenge it missed seven
useful opportunities with 31,599 potential stock-codec bytes, but none
of the tested repeat/tail refinements recovered them; the tail rule
admitted two extra unhelpful windows. These are record-level upper
bounds, not tier allocation savings.

Retain both gates unchanged. Next optimize work already known to be
unnecessary on rejected or over-limit native attempts (MA154).
