# LR439: calibrate a bounded sampling rule against exact record savings

The LR437/438 positional approximations may alias when pack order repeats.
Build an exact per-record compression receipt on two independent official
release gzips plus uncompressed release contents, at matched physical pack
layouts. Record only logical bytes, chosen compressed length, and physical
pack metadata. Compare prefix, fixed placement, independently randomized
byte offsets, and an adaptive two-stage budget in a hosted receipt replay.
Track wrong decision cost, observed probe bytes, and how often an
inconclusive rule abstains. No default recommendation from simulations;
an actual held-out physical rewrite and read regression check is required.

FAST '13 Harnik et al. derive sampling with random locations for on-disk
compressibility; use byte probability rather than treating every CDC record
equally. FAST '16 extends to combined deduplication and compression with
gradual sampling when the estimate is too loose. Here liveness comes from an
exact scan; the estimate is only for re-encoding. FAST '26 RubikFS motivates
testing cluster sensitivity but changes read-only image arrangement, unlike
this same-layout screen. No claim that their gains transfer.
