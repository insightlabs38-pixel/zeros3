# LR882 source fit

- [DJFS, FAST 2025, §3](https://www.usenix.org/system/files/fast25-yoo.pdf) analyzes transaction coalescing and lock-up due to coarse journaling; it separates journals by directory on different hardware. ZeroS3 keeps one ordered journal and transfers only the contention question.
- [FastCommit, USENIX ATC 2024, §5](https://www.usenix.org/system/files/atc24-shirwadkar.pdf) shortens the data written before acknowledgment. The tested ZeroS3 change uses the same checked abort records, reducing barriers rather than deferring any required durability.
- [RaaS, SIGMOD 2026, §1 and §3](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_RaaS.pdf) distinguishes immediate write cost from later replay work. For this local prototype count both group barriers and surviving abort frames, and do not assume smaller write latency means cheaper replay.
