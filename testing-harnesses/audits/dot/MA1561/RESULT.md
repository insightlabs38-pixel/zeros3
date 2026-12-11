# MA1561: narrow output after verifying the original raw block

Test-only shape: in the manifest reader, for one small raw
remote span, borrow scratch for the existing whole proof unit,
verify the identical blocks and then copy the caller's exact
requested slice. The authority caller is unchanged so it can
retain its verified adjacent spans. No cache, range, validation,
byte transfer or asset-format change.

Real Git and FFmpeg release packs, 1,536 exact signed 4 KiB/64 KiB
reads across interleaved ordinary and experimental lanes. With
warm sparse search, the candidate takes its path in 47 of 64
reads and lowers total process allocation 24–25%. GET counts and
bytes match every cold pair, and warm passes make no calls.
Warm wall rose 5–7% in two stable sparse pairs; the third
baseline had a large local stall. Wider controls were mixed.

**Hold a default.** This is a real allocation/CPU tradeoff, not a
drop-in speedup. A caller-owned output or a measured memory
constraint might justify revisiting the narrow path.
