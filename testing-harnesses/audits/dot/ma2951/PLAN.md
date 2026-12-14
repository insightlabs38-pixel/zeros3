# MA2951 · Qualify private legacy read scratch on MA2948

Reuse the MA2949 per-file content buffer, never the emitted frames.
Keep the existing full validation and directory/group sync and
error behavior; discard capacity above 256 KiB after each large
input. Verify exact compact and many-piece migration, abrupt
process recovery, older layout/tomb handling, normal/race,
producer identity and both Linux builds. No format change or
peak-heap claim.
