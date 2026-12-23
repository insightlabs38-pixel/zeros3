# Ideas beyond DF150
1. **One barrier per generation, for volumes and trees.** Publishing a root is a new file, a rename and two more barriers, three quarters of
   a small commit's CPU. Roots as records of one append-only log per store, or of the segment that already takes the chunks, would leave one.
   It changes the root format and the capture of both kinds.
2. **Rows as the unit of replication.** Equal maps have equal trees, so two stores can find what differs between any two generations of a tree
   by comparing node digests, without a shared base generation.
