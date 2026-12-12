# MA2310: standalone single-buffer segment seal
Base DF82/83 0796cc9ed88035b0f0ab2eb330faddd6a65dd936, engine 649a7525f33c60466fbab33a24e5dac106814c97. Reserve exactly the index and footer size in one tail, fill the existing layouts, and use the existing single WriteAt. Keep the body digest, index CRC, verify, fsync, rename/link and locator order unchanged.

MA2304 measured independently verified v1/v2 packs and ~31% less seal allocation with 16,384 entries; this is not a foreground PUT timing claim. Reproduce the clean patch with bash ma2310/run.sh after MA2304's benchmark. The harness checks actual acknowledged object writes, rollover and rotation, adoption and torn-tail recovery, and concurrent readers against the unchanged production path.

Verified engine blob 3fc0501014c0f20228f2c2d96b17c9c7bf7e05b0: nine focused and six race checks, both Linux builds, regenerated producer identity and byte-for-byte patch reapplication.
