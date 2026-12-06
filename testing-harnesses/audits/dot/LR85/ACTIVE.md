# LR85 active: foreground interference and background checkpoint size

Production pack staging prepares up to 64 records or 8 MiB before invoking its optional checkpoint; fixed/adaptive maintenance pacing is not preemptive. Smaller windows increase checkpoint opportunities but also increase worker startup and alter overlap. Compare no yielding, current adaptive yielding, fixed 16-row windows and pressure-responsive 16/64 windows. Dynamic mode only sees foreground work at window boundaries. Do not infer a production change from replay.

The replay uses a deterministic two-population shared CPU model, 300 cells, with unconstrained work, baseline, fixed smaller, instantaneous pressure and 8 ms hysteresis. Report tail and background jointly. The native harness stages ordinary engine records while performing signed, byte-verified 4 KiB loopback Range GETs. It measures whole foreground and overlapping counts and checks actual staged pack output. No changed production default.
