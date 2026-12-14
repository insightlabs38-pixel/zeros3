# MA3324: Copy the 32-byte transaction predecessor, not all appended frames

`publishUnit` concatenates old tail and all encoded frames,
then retains a suffix view into that allocation. Retain a
detached 32-byte suffix with byte-for-byte same chaining input.
Do not alias reusable grouped frame buffers; the old predecessor
stays readable for any callback also completing the old unit.
Neither physical log nor its ordering changes.

Price the copy isolated from filesystem sync at four sizes.
Compare 9,409 exact boundary pairs and actual journal tail
bytes after 40 consecutive native units, then read reopened
objects. Preserve shared-open old/new visibility, panic recovery,
seal-sync failure and wait behavior, and both Linux builds.
