# MA1841: Share pre-sized raw staging slots within one exclusive carry

Standalone against DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
Supersedes MA1838/MA1832, overlaps MA1831, and should not be stacked
on them blindly. Reuse the same two slot owners across output packs,
dropping both slots before the final publication work. Preservation of
existing hash, proof, retirement, and staging-cap rules is unchanged.

Zero-fuzz application is byte-exact; unchanged producer output sums and
one refreshed stamp. Six focused, five race, and Linux amd64/arm64 builds
passed. Native multi-output tests copied all 576 records per lane
for fixed 64 KiB and mixed 8–256 KiB input, and signed ranges matched
after reopen. Direct staging proof compares exact digests and checks that
a cap abort drains the prepared window without leaking a staged file.

[MA1833](../MA1833/) separately measured ~50% lower allocations with
three fixed-size outputs. [LR608](../LR608/) reconciles the five mixed-size
output lengths and shows they take the existing serial staging path
at the 12 MiB target, so this patch should **not** be assumed to deliver
the same allocation reduction there. Separate serial tests are needed.
