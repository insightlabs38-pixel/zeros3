# MA4532: obsolete root slot memory actually retained across GC
In isolated stock/candidate tests, perform 65,536 deterministic root-cache actions and measure retained Go heap after a forced GC. These are five-run medians of isolated cache delta, not RSS/disk/prod serving latency.

| Sequence | Stock queue / retained heap | Candidate queue / retained heap |
|---|---:|---:|
| Unique root add/drop with no live roots | 65,536 / 6,374,000 B | 0 / 9,216 B |
| Repeated same root, same signature | 65,536 / 4,276,456 B | 1 / 344 B |
| Churn with 2,048 live roots | 67,584 / 6,357,600 B | 2,048 / 778,672 B |

The live root counts and payload charges are equal. Queue backing capacity does not become zero: the first candidate keeps 146 available positions for amortized reuse. Signed correctness and changed-generation semantics remain in MA4528/MA4530; no actual production frequency is inferred from this synthetic sequence.
