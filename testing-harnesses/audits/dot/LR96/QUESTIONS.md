# LR96 conditions

- On the exact unchanged native LZRC streams, count ordinary matches,
  external-only matches, crossings, and long periodic overlaps.
  Periodic 1/2/4/8-byte replication is mathematically legitimate
  when the repetition matches the width; verify every tested output.
- Compare the original cached prefix, the earlier virtual decoder,
  and independent inline fast paths for copy source and preceding
  literal. New holdouts Spark and Zookeeper use the LR94 pinned
  raw inputs, plus an ELF slice not used in MA158's native range test.
- Separate phase and amount of output requested, report memory and
  emitted/output byte invariance. No unsafe reads, no format shift.
