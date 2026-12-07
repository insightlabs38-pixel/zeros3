# MA297: reuse parsed page storage across remote LIST calls

**LIMITED, not selected.** MA296 no longer keeps every completed row. This preview reuses the transient XML row arrays within one multi-page scan. It clears the whole backing store before every attempt, discards unusually large capacities, and only publishes a page after the existing complete response and XML checks. The retry fixture includes partially populated rows, absent fields and token reset, so stale page data cannot silently become the next response.

| Signed scan, 1,000 objects per page | Old → new cumulative heap | Candidate / stock A/A |
|---|---:|---:|
| 12 pages | 24.43 → 22.51 MB | .993× / 1.006× |
| 64 pages | 128.76 → 117.85 MB | 1.047× / .998× |

The parser-only control saved 167 KB per 1,000-object page and was near throughput controls. The unusually wide 4,000-item stress page exceeded retained capacity and took the no-reuse path. True wide scans allocate less in total, but the loop retains one prior page's backing store during remote idle time and the longer signed panel shows a modest wall cost. The simpler selected MA296 path remains unchanged.

Saved proof covers exact body counts, invalid and partial attempts, empty pages and signed native transport. This change was not promoted or sent to the development branch. [Reproduction](REPRODUCE.md).
