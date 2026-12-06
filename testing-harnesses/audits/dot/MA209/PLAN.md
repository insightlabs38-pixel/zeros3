# MA209: Seal assembly and verification scratch
Extend the MA208 seal-only control. Run independent variants for direct
frame fill, deriving the expected complete digest before sync while the
ordinary post-sync reader still verifies, and capping both input and
staged verifier scratch. Measure authenticated native ext4 segment and
descriptor bytes across identical store clones, multiple incremental
cycles and larger real frame encodings. Do not remove post-sync hashing,
format parsing, inflation-CRC checks, source comparison or any sync.
Decide on exact patches using whole seal timings, allocation volumes,
count and wire hashes, not a single isolated counter.
