# LR1110: verified degraded reads have a bounded geometry frontier

[LESS (FAST '26)](https://www.usenix.org/system/files/fast26-cheng.pdf)
places repair-related sub-blocks together, optimizing seeks alongside
bytes. [DRBoost (FAST '26)](https://www.usenix.org/system/files/fast26-niu.pdf)
also distinguishes range reconstruction from healthy-layout fragmentation.
Neither changes what ZeroS3's existing ZSPAR1 digest can prove. DF120's
optional F37 replay prices observed shard-range demand but its parity
is in memory; it does not qualify remote authenticated partial repair.

The exact geometry model assumes one missing 1 MiB member and seven
data helpers plus parity. At the current 1 MiB proof grid, every tested
nonempty range needs 8 MiB of helper input for proof-complete reconstruction.
With hypothetical 64 KiB proof units, a single unaligned 4 KiB range
takes 512 KiB of helper input, but 16 scattered probes still need 8 MiB.
At 16 KiB, the scatter falls to 2 MiB, with 128 disjoint reads instead
of eight if every run is fetched separately; the same 64 KiB of
clustered demand instead needs 640 KiB in eight reads. Near-whole
demand is nearly unchanged. SHA-256 proof storage for the eight data
members rises from 256 B per stripe to 4/16/64 KiB as the unit shrinks;
parity-side proofs and framing, if required, would be additional.

This is a union-of-verified-ranges calculation, not physical I/O,
WAN latency, or a statement about currently valid sub-block proofs.
Use side-by-side dense/scatter/cluster controls and authenticated
range metadata before promoting a new protected tier. The applicable
lesson from [DINGO (OSDI '26)](https://www.usenix.org/system/files/osdi26-athlur.pdf)
is to expose safe reordering of offline verification, not to delay
foreground repair or reuse an earlier full remote proof across commands.
