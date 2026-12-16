# LR1028: two aligned cuts hedge client shapes, but not frame cost

Replay the ten saved Arrow and DuckDB metadata traces. Compare
the End-64 uniform terminal frame, the exact DuckDB trailing
16,376-byte body frame, and a joint layout with terminal cuts at
65,528 and 16,376 body bytes plus preceding 64 KiB pieces.
We have not published or served the joint layout natively.

The joint cuts retain every cold byte saving of Tail-16 on DuckDB
relative to End-64, and avoid the Tail-16 Arrow byte penalty. But
Arrow moves from 4 to 6 logical frame touches vs End-64 to save
just 8 source bytes. The newer DuckDB uses one extra frame to save
49,160 B in both files; prefetch-off uses an extra with no byte
win. On the older DuckDB, joint retains End-64's frame count and
saves 65,536 B. Every ideal reused body union is identical.

A dual boundary is therefore a useful fallback model, not a
default choice. It makes sense to price independently authenticated
frames, packed co-location/cache, and allocated blocks together.
Without those controls a byte-only result would overstate the win.
