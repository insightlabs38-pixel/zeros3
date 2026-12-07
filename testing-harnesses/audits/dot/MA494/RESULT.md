# MA494: profile reveals a format-agnostic short-read cost
Canonical MA479 physically reconstructed 10,000 checked byte ranges, 1,000 each across five authentic HAR native fixtures × middle/tail. [Code](ma494_profile_parquet_test.go.txt), pinned MA492 inputs. Profile samples include one-time store construction, while timed benchmark counters exclude it.

* In all ten profiles, `(*repChanWriter).Write` allocates 250.83 MiB (sampled), consistent with **one 256 KiB allocation for every 4 KiB payload**. It is 56.7% of 16-column uncompressed middle-range allocated space. This is the largest format-agnostic opportunity.
* At width 561, recipe parsing is 32.5–38.0% cumulative sampled CPU and ~43.4% allocated bytes cumulative even for tail reads. Parsed page headers alone comprise ~6.5% of allocated bytes. These observations support MA493 without attributing all parse cost to the header.
* The narrow Zstd body dominates with match model and history allocation, but the tail is materially cheaper. Follow up after isolating MA497; do not generalize MA479's prior Zstd memory results to this logical Parquet path without receipts.

[MA497](../MA497/PLAN.md) isolates sizing without changing the publish threshold. Profiles are ordinary allocations/CPU, no end-to-end network inference or output-limit relaxation.
