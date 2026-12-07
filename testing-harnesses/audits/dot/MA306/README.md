# MA306: Stage verified listing timestamps, not a second XML row table

**Selected for less allocation, not a latency guarantee.** The namespace page
already supplies each key, ETag, and size. Preflight keeps a timestamp for
each row in original order, rather than duplicating fields and allocating a
formatted date per row. Key and date formatting happen only after the full
page passes the existing manifest and error-order checks. No cache or stored
format changes, and no successful response before full preflight.

Paired signed loopback requests against the prior row materializer, seven
rotations and two incumbent controls. Times for nonempty pages overlap
controls in some cells; allocation results are the main finding.

| Cell | Candidate / A time | A/A | Median process bytes A → candidate |
|---|---:|---:|---:|
| 128 warm | .907 | .915 | 106,056 → 96,664 |
| 1,000 warm | .950 | .999 | 664,992 → 591,480 |
| 1,000 purged | .971 | .926 | 1,755,628 → 1,682,216 |
| 1,000 mixed URL/prefixes warm | .976 | 1.005 | 679,096 → 621,952 |
| 1,000 mixed URL/prefixes purged | 1.019 | .978 | 1,541,968 → 1,469,900 |

The first ablation had prepared timestamps in both arms, so it exaggerated
the amount saved versus the actual prior preflight. Replaced the comparator
with the original combined preflight/materializer before making any claim.
Its XML writer and the selected variant share the same fixed-schema emission
helper. The empty-row allocation does not increase materially.

Both paired runs require byte-equivalent responses and first/middle/last
missing-manifest errors. A clean-source differential adds 750 cases with
long and malformed keys, timestamps, ETags, raw and URL modes. No profile
claim beyond the captured single-client loopback workload.
