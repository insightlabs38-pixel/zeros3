# MA295: stream remote LIST XML without changing page acceptance

**EFFECTIVE for allocation; not a general request latency gain.** Decode successful replies from a bounded reader rather than allocating a second copy of their raw body. Always consume and check the complete bounded response before returning a parsed page. A transport or size error still takes precedence over a parser error and remains retryable. The caller only receives the completed page, so a truncated response does not leave rows or a continuation token behind on retry. Non-success status handling stays on the old path.

| Signed native loopback reply | Allocation old → new per page | Candidate / stock A/A |
|---|---:|---:|
| 32 objects | 94.2 → 85.7 KB | .843× / 1.064× |
| 1,000 objects | 2.57 → 2.14 MB | .870× / .902× |
| 4,000-object stress reply | 10.22 → 8.71 MB | 1.046× / 1.171× |

The no-network decode control at 1,000 objects saved 422 KB with 1.064× wall versus 1.002× A/A, so report a memory improvement, not a universal speed gain. Same XML type, raw-size bound, parser semantics, continuation filters and error classes. Differential fixtures cover valid and invalid XML, read faults after valid/invalid prefixes, trailing data, and both length and stream caps. Real signed two-page mock retries a cut first response and excludes an unknown-age row without exposing partial data. Managed remote backup and collection focused qualification was retained. No real bucket or public network measurements. [Reproduction](REPRODUCE.md).
