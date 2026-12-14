# MA3210 · Packed hints obey the existing producer identity fence

Keep the checked 169-entry, 532,480-byte packed cache available.
Change only the build identity through the owner's existing test
seam, with old loose entries parked. None of the old packed reads
or hints matched the new identity. The first new-generation passes
regenerated 54, 48 and 114 encodings for curl, CMake and libarchive;
the following passes had zero option misses and zero encodes.

Returning to the old identity used the still-exact old group again.
All three graph digests and live objects stayed exact in normal and
race. This protects the prototype's use of existing immutable keys;
it does not propose retaining multiple generations under a budget
or a production cache-format change.
