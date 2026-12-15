# MA3427: signed bulk fetch allocation factorial
Actual loopback signed fetch at the 4,096-record cap, five matched
rounds, two case distributions. Per complete signed fetch:

| Descriptor case | Stock | Binary compare only | Descriptor scratch only | Combined |
|---|---:|---:|---:|---:|
| Lowercase | 10.98 MB | 10.46 MB | 10.59 MB | 10.06 MB |
| Mixed case | 11.11 MB | 10.45 MB | 10.72 MB | 10.06 MB |

The combined path saved about 16,384–18,432 allocations across client
and server per batch. All paired allocation directions favored the
candidate. Full signed timing remained mixed; no latency claim.
491,520 verified records ordinary; 61,440 in the independent
512-row race lane. Exact unchanged normalized requests, response
framing, bytes, order, duplicate refusal, replication and partial
repair. Each payload still gets its original SHA-256 verification.
MA3431 gates the clean combined patch.
