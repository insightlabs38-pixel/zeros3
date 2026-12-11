# MA1544: request formatting in the actual signed range client

A/B used the real ZeroS3 HTTP request path and SigV4 signer over a
process-local transport. Mock asserted the known correct namespace,
Range and payload-signature headers. All 48 known valid reads
returned exact bytes. Each paired timing changes URL prefix caching
and range header formatting independently; no cache, retry, auth
or network behavior is changed by the experiment.

| Read | Stock heap bytes / allocations | Both candidate |
|---|---:|---:|
| 16 KiB | 4,933 / 73 | 4,819 / 69 |
| 64 KiB | 4,933 / 73 | 4,821 / 69 |

Root caching saves about 100 allocated bytes and two objects;
formatter saves about 16 bytes and two more. Paired wall was
noisy, including an outlier in a comparator lane, so do not claim
a WAN latency or throughput improvement. The clean patch still
needs real signed endpoint and remote-config refresh qualification.
