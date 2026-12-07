# LR266: actual pack-cache control works on ext4, not the default temp mount

Compared the **same exact native test binary and inputs** on the default temp directory (tmpfs) and a private temp directory on the workspace ext4 volume. No global eviction or mount changes. All **432 range results** matched the source bytes. For each mount, 105 of 108 pairs also matched engine pack demand and ReadAt count. One first 4 KiB pair per file had different engine warmup work; retain exact bytes and both traces, exclude those pairs from timing attribution.

- On tmpfs, every requested eviction returned success yet the inspected pages stayed resident and process physical read counters showed **0 bytes**. This is an explicit negative control, not a timing method.
- On ext4, all six 4/64 KiB fixture lanes meet the published mincore, process I/O and time criteria, and **warm accounted bytes were zero**. Local Linux file-page cold/primed median paired wall ratios are **2.60–3.95× for 4 KiB** and **1.38–1.70× for 64 KiB**.
- In the 4 KiB lanes, cold median process-read accounting was 36,864–90,112 B while exact packed demand was 9,683–17,353 B: **3.81–6.22× by ratio of medians**. Disk accounting can include readahead and other I/O from this process; it does not attribute every byte to a particular pack read. No claim about physical media internals, network or user deployment.

For future local-cold measurements, pin the fixture mount, observe residency, verify process I/O and exact outputs, and price the engine's actual submitted pack demand separately. [LR269](../LR269/PLAN.md) tests whether descriptor-level readahead can explain part of the gap without perturbing the engine. Raw logs decode with `base64 -d FILE | gzip -d`.
