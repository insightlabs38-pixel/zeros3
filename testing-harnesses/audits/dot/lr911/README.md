# LR911: scratch allocation is not borrowed backing lifetime

- [Linux FUSE io_uring design, §3.4](https://www.kernel.org/doc/html/next/filesystems/fuse/fuse-io-uring.html#zero-copy)
  explicitly retains page backing through request completion,
  with ordinary handling for other data. That kernel feature
  and its privileges are not ZeroS3 requirements.
- [WSBuffer, FAST 2026](https://www.usenix.org/system/files/fast26-zhan.pdf)
  keeps buffering for the ill-suited parts of a write while
  bypassing it for eligible aligned data. Transfer only the
  separation of the fast path and fallback, not its storage
  or latency gains.
- [MA3360](../ma3360/README.md) uses existing verified whole
  backing for selected archive programs, not a kernel or
  storage zero-copy path. The LZRC decoder creates its own
  output, but pending compressed slices may retain entire
  source buffers until decode rejoins.

`backing.js` prices reachable unique bytes with eight 1,200 B
payloads across four 32 KiB pieces. The normal roomy scan
model avoids 4,800 B scratch with no extra backing. A 32 KiB
cache retains 98,304 B of otherwise released backing during
the batch, so net reachable bytes rise 93,504 B. A previously
evicted but locally held first piece reverses the result even
with a roomy cache. These are geometry controls, not observed
heap or user workloads.

Before selecting borrowing, test actual raw/packed ownership
under cache turnover. Prefer reusing resident cache backing that
will remain referenced across the work, or cap retained whole
buffers and copy in doubtful cases. Do not count allocation
bytes saved as peak memory savings.
