# MA3584: clean bounded raw assembly slot scratch
Request total at least 8 MiB; reusable arenas only for raw
packed records. Parallel workers borrow the arena of the
actual in-flight ring slot. The inline reader has one arena.
Reuse is confined to the existing verified read and retained
capacity stays bounded. No changed digest, pack representation,
read fallback, checksum, or durability. Separate from MA3580.

Eight ordinary and seven runtime race groups, exact current
producer, forward/inverse and both Linux builds. Actual signed
completion and readback across raw serial/parallel, physically
loose, compressed and below-guard raw fixtures, with
independent assembly/chunk identity, prefix and race controls.
MA3578 provides controlled method pricing, not signed
throughput. MA3586 prices interaction on real release data.
