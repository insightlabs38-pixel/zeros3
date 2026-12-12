# MA1727 | Read a smaller speculative block-table prefix

Change only the test-only local reader's first table read. Try capacity for 16 or 32 KiB blocks rather than reserving bytes for the maximum number of 4 KiB blocks. If a valid record needs a larger table, fetch the remaining portion; then run the same full table parser and authenticated block decode. No remote or aligned-window change.

In 576 exact signed reads with 32 KiB blocked control packs, the 32 KiB assumption reduced 4 KiB aggregate file return bytes from 646,775 to 626,939 (B5) and 516,845 to 486,929 (release). Their call counts stayed 133 and 114. The 64 KiB cells also used fewer bytes but call counts varied slightly. Whole-record controls remained exact. Compare compact 4/8 KiB blocks and native cold encodings before selecting anything. These are file-read bytes, not device I/O or latency.
