# MA2649: compare exact roster sharing with simpler compression

Model native-style metadata rendering on MA2648's captured
CMake/curl sequences, preserving all ordered chunks and
metadata. Compare duplicate ordinary controls (arms 0/1),
bounded exact-roster sharing (2), fast gzip with fresh
state (3), fast gzip reusing encoder state (4), and exact
sharing followed by fast gzip (5). Validate actual gzip
decode and full descriptor reconstruction for every arm.

This compares Go rendering and a transport-compression
alternative before proposing new scope. It does not enable
HTTP compression and does not move the existing receiver's
uncompressed response cap or memory limit. An alias-aware
encoding and compressing an already-admitted response solve
different problems.

All 252 arms reconstructed exactly. Twelve aliases
rendered 740 KB unchanged, 62.8 KB grouped, 309.8 KB
gzip-only, or 26.0 KB grouped plus gzip. For those large
rosters, gzip-only performed more encoding/decoding work
than grouping. The four distinct-release arrays instead
went 163.2→68.1 KB with gzip; grouping alone did not
reduce bytes. More bandwidth savings do not establish
a latency win, and the control encoders had some GC noise.
