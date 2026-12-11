# MA1656 | Fresh inode does not make segment replay a cold-storage test

Pinned engine: `6f3505b4ce112793e6ea6245bd2485b0f8933416`. This independently controls MA1654's inconclusive cache advice on existing segment files.

Copied the actual segment data into newly created test inodes and fsynced it, verified the same complete scan result, then ran alternating direct vs. 32 KiB window reads. Both arms returned identical authenticated units; independent signed reopen returned exact object bytes on all three stores.

- 84 runs: three fixture sizes, two modes (ordinary or file-scoped DONTNEED), seven paired direct/window reads each.
- All segment pages remained resident immediately before measurement (168, 682 and 829 pages). Process storage-read bytes were zero throughout, including the advised arm. A fresh inode did not make a useful cold control here.
- The separately successful clean-file calibration in MA1654 does not transfer to these segment files. Retain only warm syscall/CPU results from MA1648; do not infer device traffic or promote the read-window change from these results.
- Do not repeat additional advisory variants on this machine. A dedicated test volume with a separately verified cold fixture would be needed for a cold claim. The current follow-up tests removing the redundant read path altogether during exclusive owner open, not getting more from cache advice.

Linux references: [mincore(2)](https://man7.org/linux/man-pages/man2/mincore.2.html), [posix_fadvise(2)](https://www.man7.org/linux/man-pages/man2/posix_fadvise.2.html).
