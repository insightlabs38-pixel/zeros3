# MA1553: grouping prefetch across members of one remote bundle

Each original manifest-reader prefetch group was keyed by the local
stub pointer, even when those stubs name different members of the
same immutable remote object. Test grouping by root, object key,
size and digest instead. Direct ingest used smaller controlled pack
targets to create real multiple-member bundles from Git and FFmpeg
release archives; no wire-format or sidecar changes.

All 48 signed replay responses were exact. In 3 whole-read pairs,
stock made 35–36 GETs and grouped made 14–17, with exactly
18,999,988 remote payload bytes. Whole-read wall performance
was mixed; using fewer request operations is the demonstrated win.
In all mixed-range pairs, naïve grouping used 20 vs 22 GETs but
read 7,707,702 vs 6,593,590 B (+17%) after bridging new gaps.
**Hold naïve grouping.** Require a whole-read guard and no newly
requested cache pages before considering an implementation.
