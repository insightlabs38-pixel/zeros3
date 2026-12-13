# MA2846: qualify bounded digest-map reuse only for small packs

MA2844 favored the original trim control on wide-to-tiny native loads;
the alternate demand hint regressed wide-only work. Qualify a clean
scope that can drop an oversized map only at 512 rows or fewer, leaving
the measured wide-to-mid and wide-only lanes out. Keep the original
first-repeat result and complete CRC, digest and row validation.

Replay actual wide/tiny worker loads, exact ordinary duplicate checks,
V1/V2 signed publication anchors, normal/race focus, source metadata,
and native Linux builds. Do not fold in a new wire layout or the
bounded-inline experiment, and do not claim whole-store startup gains.
