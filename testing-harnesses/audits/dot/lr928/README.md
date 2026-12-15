# LR928: expiry age is not the same objective as reclaimed bytes
Independent read-only sensitivity with SHA-verified curl 8.19–8.24
and CMake 4.2.3/4.3.5/4.3.6 release files. Age follows release order;
the latest release's exact hashes are protected. A separate burst
multiplies the newest eligible release eightfold. Compare uniform
128, oldest within 512, and oldest among all over 24 paired seeds.

Hash entire members in memory without extracting them. Count
reclaim only if no unselected or protected copy of the entire
digest remains. This is a whole-file sharing proxy: actual CDC
chunks, metadata blocks, multipart behavior and workload arrival
patterns are not inferred from the archives.

Balanced curl: oldest-all proxy 350 vs 292 KB at median but
wins only 13/24; balanced CMake 72 vs 27 KB (23/24).
With the newest-eligible burst, curl 364 vs 64 KB and CMake
37.6 vs 1.5 KB. In the CMake burst the oldest choice actually
selected fewer logical bytes (212 vs 313 KB) while improving the
proxy; evaluating nominal aborted bytes alone can reverse the
conclusion. These traces do not justify paying a long lock scan.

MA3548 checks actual multipart parts and reclaimed ext4 loose
blocks on a subset with explicit burst/protected roots.
