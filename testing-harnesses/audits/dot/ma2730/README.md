# MA2730: reuse a verified index for the keep-unchanged shape preflight

Use the carry planner's already loaded index for the cheap shape check.
The actual file still goes through the full verified read, including its
order, logical length, codec, re-encoded bytes, and original pack ID.
This does not relax the existing safety checks or change packed data.

Four focused and four race checks passed, including actual identical,
mixed, compressible and bad replacement controls. The first harness
attempt handed the loader a temporary name; it correctly refused it.
The passing fixture publishes the pack under its canonical filename.

For the isolated shape check, removing the repeated load saved 61 KiB,
796 KB, and 2.39 MB of allocation per 512-, 8,192-, and 32,768-record
pack, respectively. The 32,768-record median fell from about 1.91 ms to
0.34 ms. This excludes the full verification, so these are not
whole-repack savings.

Standalone experimental patch against MA2709; not in the MA2729
composite and not separately source-stamped or deployed.
