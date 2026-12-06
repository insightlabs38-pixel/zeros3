# LR144: truncate sort work, never the digest key

MA220 folds strongly repetitive bundle plans, but unique or late-repeat
input still sorts full 36-byte descriptors. Compare six portable Go
arms: stock, first-64-bit comparator with exact suffix fallback, guarded
or unguarded first-byte in-place partition, guarded first-12-bit
partition, and first-byte out-of-place scatter. Preserve exact
lexicographic SHA and accompanying lengths. No approximate identity.

Test 4,096/32,768/262,144 descriptors × six distributions × five
pair rotations × six methods on two independent pinned payload seeds.
These are digest-shape controls, not representative production traces.
Track wall and allocated bytes excluding input clone, canonical unique
inventory hash and exact ordered value equality. Prioritize guarding
sorted/reversed inputs and heavily skewed prefixes. Any selected
engine change needs native full/thin verification and bounded stack
state, plus exact proof of repeat counts and failure containment.
