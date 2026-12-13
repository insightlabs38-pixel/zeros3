# LR818: contiguous object extents are not contiguous digest keys

[RASK (FAST 2026)](https://www.usenix.org/system/files/fast26-zhao.pdf)
exploits ordered logical block addresses; range-aware split/merge limits
fragmentation and overlap-aware search resolves recent writes first.
This does not imply a range-compressible SHA-256 key space.

Verified body SHA-256 plus footer/index CRC32C of every native pack.
In digest order only 1 of 131,071 tiny-pack adjacent key pairs and 2
of 287 wide-pack pairs were physically adjacent in forward order.
Object order deliberately preserves placement in these two fixtures:
under a 1 MiB zero-gap bound, each original signed request fits in
one modeled extent (96 tiny / 108 wide), with no record overfetch.
The 256 KiB bound splits 18 wide extents. Do not infer these
fractions for ordinary chunking, ingestion or deduplicated histories.

An ideal eight-window request FIFO with no duplicate async fills:

| Fixture | Exact record bytes | 128 KiB windows | 16 KiB windows |
|---|---:|---:|---:|
| Tiny, 96 requests | 423,680 | 12,582,912 / 96 reads | 2,360,224 / 144 reads |
| Wide, 108 requests | 12,782,640 | 25,581,024 / 195 reads | 12,825,856 / 195 reads |

Counts are accounting on authenticated fixture layouts, not measured
I/O or native latency. Smaller windows trade extra fetches for fewer
bytes on tiny pieces; wide pieces already exceed the smaller granularity.
Keep hashes and all current read checks. Test real in-flight duplication
and native window sizing before changing even the opt-in path.
MA2793 separately traces a normal three-version archived store; planted
contiguity is not a substitute for that negative control.

[MA2793](../ma2793/README.md) closed the natural control: 288 observed
range callbacks on 216 signed reads stayed at 288 zero-gap extents
in serving order. Do not generalize the planted contiguous layout.
