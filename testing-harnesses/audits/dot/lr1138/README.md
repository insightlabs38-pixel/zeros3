# LR1138: distribution of pinned packs, not just a survivor fraction

Use MA4616's measured ext4 allocation: 16 packs, 64 records per pack,
24,576 allocated bytes per old pack, and 4,096 per loose survivor.
The model samples live identities uniformly without replacement and
computes the full distribution of how many old packs are pinned. The
state tracks only how many packs have ever been hit and how many
survivors are already chosen. The next survivor is in an unused pack
with probability (16 - active) * 64 / (1024 - chosen). Match against
exhaustive subset enumeration for 105 smaller configurations.

- 16 uniform survivors retain about 254 KB in old packs versus 66 KB
  loose. The measured placements span 25 KB clustered to 393 KB
  scattered. Uniform assignment is a model, not a repository trace.
- At 96 survivors, the expected old-pack space is slightly less than
  loose, but 97.6% of assignments merely tie. At 97 survivors the old
  packs are smaller for every placement in this particular fixture.
- The allocation estimates exclude new pack writes, filesystem metadata,
  and pruning time. Independent short cohorts can reverse the storage
  choice. There is no global survivor-percent threshold.

Reproduce with `node occupancy.js`; the same script was evaluated in
the hosted runtime before being copied to the native workspace. Like
[MINOS §3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
and [DOGI §3](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf),
the result separates placement from eventual reclamation. Unlike
block overwrites, ZeroS3's invalidation signal must include released
roots, retained snapshots, and shared references. A production choice
still needs a retained-root trace and an authenticated backup holdout.
