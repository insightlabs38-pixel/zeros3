# MA2866 — Directory-only CPU improvement does not shift large reopen

On the same 4,096 native packs, full read-only reopen CPU and wall
stayed near stock both with and without 16,384 unrelated entries.
Allocation fell 5.7% clean and 4.4% cluttered in all seven pairs.
The 16-pack small control favored the reordered branch by roughly
20% median CPU, but allocated the same and is not a startup claim
without repeat qualification.

All 252 signed ranges, deep verify, names and directory pack bytes
were exact across the three lanes. The directory-only MA2858 result
was real for its scope, not an end-to-end CPU win. Keep as a
memory candidate; do not publish as a separate default patch.
