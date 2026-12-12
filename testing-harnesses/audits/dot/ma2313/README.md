# MA2313: bounded pack index emission for large indexes
Applies to read-only DF82/83 commit 0796cc9ed88035b0f0ab2eb330faddd6a65dd936, engine 649a7525f33c60466fbab33a24e5dac106814c97. At 1,024 records and above, serialize at most 128 rows at a time and update CRC32C incrementally. Small indexes use the original path. Pack byte order, writer buffering and flush/sync ordering, expected digest, footer and validation are unchanged. The 128-entry workspace is bounded independently of pack length.

MA2298 and MA2309 measured 16,384-record finalizer allocation falling from about 853 KB to 7 KB, not a whole-pack savings. The repeat did not reproduce a large V2 CPU regression; timing variation remains material, especially in tiny and boundary fixtures. Golden outputs for actual v1/v2 packs are from MA2309's independent stock runs. Reproduce with bash ma2313/run.sh after MA2309.

Verified engine blob c8be91a3d1a231ff2790f9133a49c96741726bcd: the four stock SHA fixtures, seven focused tests, five race tests, both Linux builds, producer identity, and exact patch reapplication passed.
