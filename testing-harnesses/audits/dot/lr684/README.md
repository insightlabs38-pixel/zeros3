# LR684: Discard-based reclamation as a physical upper bound

[DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf) avoids some copying by discarding ranges at a storage layer explicitly designed to recognize them. [AegonKV, FAST '25](https://www.usenix.org/system/files/fast25-duan.pdf) offloads validity filtering and migration instead. Neither directly carries over to a ZeroS3 file whose frames, seals, and rebuild scan are validated.

The Linux harness uses the actual supersession pattern of the curl MA2139 fixture. It identifies fully obsolete 4 KiB page intervals from the real winner map and frame positions while keeping header, live frame and seal blocks. It measures hole punching only on disposable, non-store shadow files, checks every unaffected byte, and compares with ordinary real grouped compaction and exact reopened objects. Logical intervals do not imply validity of modifying an authority group in place. The shadow data are not a native format.

- Actual authority groups: 1,183,744 allocated bytes before normal compaction; 8,192 after. Normal compaction copies 8,060 logical frame bytes.
- All sealed-group shadow files: 1,114,112 allocated bytes before, 102,400 after; measured release of 1,011,712 bytes exactly matches the full-page bound. Including the separately untouched active group's original allocation would leave 172,032 bytes.
- That bound overwrites 1,004,203 nonzero bytes from real stored frames. A sparse file on its own does not reproduce the scan/index contract. Existing stock compaction both preserves the contract and reclaims more on this deliberately dead-heavy input. There is no basis to add discard handling to live ZeroS3 groups.
