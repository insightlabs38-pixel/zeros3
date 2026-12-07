# MA292: search actual context joints without assuming sorting pays

**NEGATIVE_WITH_EVIDENCE for a default.** Contexts which are not fully covered by native windows can still be kept if each remaining short gap is exactly a live record suffix followed by a live record prefix. Consider memoized exact lookups and sorted head/reverse-tail vectors instead of scanning the record ends for each candidate split.

| Genuine fed records, exact joint proof; stock A/A near 1 | Sorted, accepted / refused | Memo, accepted / refused |
|---|---:|---:|
| 128 records, 8 joints | 2.649× / 1.986× | 1.598× / 1.593× |
| 128 records, 36 joints | .546× / .603× | 1.520× / 1.513× |
| 512 records, 36 joints | .546× / .561× | 1.391× / 1.396× |
| 2,048 records, 8 joints | 4.185× / 3.984× | 1.322× / 1.354× |
| 2,048 records, 36 joints | 1.375× / .996× | 1.572× / 1.338× |

The synthetic kernel grid looked better for sorted ends: preset 2,048-record, 36-gap states ran .292–.425×. That did not generalize to genuine fed data with the same row/gap counts. At actual 30-byte joints there is just one valid split and sorting cost can dominate. Memoized lookups also failed to pay when few queries repeated.

The 320 generated state comparisons and 18 native fed panels all agreed with the unchanged verdict. Sorting gets a separate ordered copy and never changes coverage state. No production patch selected. Any new test should record actual queried split counts and rank of the successful witness before layering an accelerator. [Reproduction](REPRODUCE.md).
