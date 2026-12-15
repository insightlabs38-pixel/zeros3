# MA3662: pin and qualify DF106/DF107 integration read-only

Verified closure 4064266c79cff4e8998e370d24894d95fe975aaa,
engine blob eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d.
The exact source tree has 375 Go/module blobs, three
different from DF104/105. Transfer no prior stamps/results.

Independently run DF106 frame tests and DF107 deflate/ZIP
restart, size routing, layout, and concurrency tests, plus
the producer gate, all eleven focused groups under race,
and Linux amd64/arm64 builds. The owners report separate
fast/authority suites; don't claim duplication of either.
Review uncoded sequential frame reads and the replay ring
for sparse and tiny-stream costs next; independently verify
actual archived inputs rather than repeating development runs.
