# MA4628: actual-ext4 packed backup scratch holdout

Both launcher mount check and in-test statfs confirm the ext4 fixture.
1,047 public Go source objects (12,593,481 bytes), 23 actual backing
files, and 32 exact signed readbacks in every arm. Every backup and
restore verifies 6,678,780 remote bytes.

| Phase | Stock / scratch ordinary alloc | Stock / scratch race alloc |
|---|---:|---:|
| Capture | 75.04 / 53.11 MB | 76.63 / 51.87 MB |
| Linked backup | 90.47 / 45.59 MB | 90.69 / 45.81 MB |
| Restore | 63.57 / 39.09 MB | 64.83 / 41.76 MB |

Ordinary regular-file allocated blocks and inode counts match exactly
across arms. The race scratch directory has one 4 KiB block less in
each scoped footprint and identical inode counts; no size saving is
claimed. Ordinary restore page-dirty attribution varied (13.45 vs
15.55 MB), while race restore matched 13.45 MB. Timing directions
reversed across ordinary/race capture and restore. The evidence supports
lower Go allocation, not faster backup, higher write amplification,
or lower device writes. MA4648 repeats the process counters.

The first scratch-race run reached ext4 but received 507 during the
loopback fixture's conditional create, before measuring. The successful
retry reused all three already completed phases and ran only the
missing scratch-race test. Published receipts and `summarize.py`
reproduce the comparison. [Corpus pin](corpus-fingerprint.json).
