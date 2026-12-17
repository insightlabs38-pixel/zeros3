# LR1126: bounded trailer-ring index checks
A hosted reference compared circular offsets to a transparent last-bytes
oracle over 45,900 writes, multiple capacities including zero, short and
oversize fragments, partial fills, and varying requested suffixes.
Only requested retained bytes are checked; the real bundle must still
pass the complete SHA, trailer bounds, JSON and member extent checks.
The hosted model does not measure allocation, network, disk or CPU.
A wrapped request for a near-limit trailer can still require one extra
linear buffer, so evaluate real bundle trailer widths separately.
MA4612 uses the native writer and signed bundle controls.

moves.js also isolates explicitly requested tail memory movement, not
allocator behavior. For a 32 MiB stream in fixed 64 KiB fragments the
current writer appends 32 MiB and explicitly compacts another 29 MiB.
The ring copies at most 32 MiB before extracting the footer/trailer;
near-limit wrapped trailer extraction can add up to another MiB.
The full SHA input is unchanged in both arms.
