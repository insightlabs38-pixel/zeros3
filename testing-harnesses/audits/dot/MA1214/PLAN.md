# MA1214: project requested remote block endpoints without table slices

The prefetch span planner materializes all pack block offset, digest
and length arrays to read just two physical endpoints. Add an optional
range projection to the unchanged common validation walk and compare
it with materialization on real DEFLATE and LZRC tables. Preserve exact
offsets, verified payload lengths, digests still used by actual range
decode, and checked signed remote reads. This is independent of
MA1211's publication read-index writer.
