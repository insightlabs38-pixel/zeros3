# Development measurements (Go's sources, 256 MB of concatenated tools; one VM, 4 vCPU; ms unless said)

- Rest of a proven chunk to the page cache: 4000 random 4 KiB reads, off/on/off/on: 654 / 523 / 693 / 473; p50 127 / 18 / 131 / 18 us. CPU equal.
- Readahead 128 / 256 / 512 / 1024 KiB, sequential, twice: 386, 377 / 303, 306 / 254, 268 / 240, 234. 100 random page faults of a mapping:
  81, 72 / 118, 100 / 144, 142 / 193, 201 (2000 faults: 620, 591 / 596, 553 / 586, 549 / 495, 476). 512 was taken.
- Workers 1 / 2 / 4 / 8 (two rounds): no arm beats another on untar, small files or walk by more than the spread; one worker is slower on
  parallel reads (1339, 1323 against 977 to 1079).
- fsync p50 with the root staged after / beside the chunks' barrier, three rounds: 923, 1245, 1062 / 904, 851, 873 us.
- Where a small file's time goes: answers take 2 to 8 us each, sending one takes 10 us (waking the client), and a file needs 7 to 9 requests.
