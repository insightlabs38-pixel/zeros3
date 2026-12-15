# MA4048: remove redundant CLR class-index work

On real Roslyn decode, MA4028 attributes about 37–38 MB flat
to class-index construction and about 30 MB to its row-index
caller. Factor two independent changes: reuse the already
identity-sorted permutation for unique classes and transfer
ownership of row handles/IDs created solely for the class index
instead of copying them in that path. Borrowed callers must
still own their input buffers, duplicate identities and repeated
handles keep their existing class/ordinal bytes. Real exact
Roslyn MGS1 rebuild and encoder component equality, randomized
lookup parity, rotated allocation/elapsed, ordinary/race.
