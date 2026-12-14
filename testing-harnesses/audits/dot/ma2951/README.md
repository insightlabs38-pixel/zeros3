# MA2951 · Qualified reusable legacy read buffer

On exact MA2948, borrow one temporary file-read buffer during
legacy enumeration. The grouped frame owns its payload before
the next read. Discard backing capacity above 256 KiB after a
read. This is a cap on retained scratch, not a maximum accepted
legacy record or a peak-heap bound. Full upfront validation,
group append and retirement order stay unchanged.

Eight focused groups passed normally and under race. Each phase
included 48 exact signed compact/many-piece reads plus 96 signed
reads from the two abrupt-process recovery controls. Both Linux
architectures built and producer identity matched.

[MA2949](../ma2949/README.md) measured 12.6%/9.5% less total
allocation for whole compact/many-piece regroup against MA2948.
This qualification is not a timing run. No format change.
Reproduce with `bash ma2951/run.sh`.
