# Beyond DF171
- **What the outside holds, kept across slices.** A family slice reads all other manifests to learn which of its components they hold. The live graph (DF49) counts exactly that after every mark; a slice
  could ask it for its own components and read only manifests committed since. It needs a rule for what changes between the mark and the slice.
