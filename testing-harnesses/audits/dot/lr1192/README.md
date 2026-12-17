# LR1192: split destination summaries from source detail

DF123/124 native window planning fetches full source and destination
descriptions concurrently. It verifies both then uses destination
identity and ETag for skip/conflict decisions, not destination chunk
payloads. The equivalence rule is whole-object SHA-256, size, content
type, and user metadata. ETag is an overwrite condition, not identity.
Unknown/failed identity stays on the full existing path. A lighter
response contract must not weaken shape checks, infer content identity
from ETag, trust unnegotiated fields, or change conflict behavior.

[Google's primary API docs on partial responses](https://docs.cloud.google.com/storage/docs/json_api)
are a useful pattern for requesting known metadata, not a reason to
change ZeroS3's current protocol. The hosted model assigns 16
heterogeneously sized objects to known unchanged, changed, or unknown.
It compares (1) current full parallel descriptions, (2) an independently
negotiated destination-only summary in the same wave, and (3) summary
of both sides then fetch complete source details only for needed objects.
The last wave costs another RTT if any details are needed. Vary links
(100/400/1,000 Mbit/s), asymmetry, shared ingress or independent links,
and RTT (1/5/25/80 ms). No native phase, transport guarantee, or net
throughput claim; model concerns planning transfer only.

| Equal link, independent ingress, 25 ms RTT | Workload | Full ms | Destination summary ms | Both + details ms |
|---|---|---:|---:|---:|
| 100 Mbit/s | same | 181.5 | 181.5 | 25.4 |
| 100 Mbit/s | oneSmall | 181.5 | 181.5 | 50.6 |
| 100 Mbit/s | oneLarge | 181.5 | 181.5 | 84.0 |
| 100 Mbit/s | mixed | 181.5 | 181.5 | 94.3 |
| 100 Mbit/s | all | 181.5 | 181.5 | 207.0 |
| 100 Mbit/s | unknownAndMiss | 181.5 | 181.5 | 83.0 |
| 1000 Mbit/s | same | 40.7 | 40.7 | 25.0 |
| 1000 Mbit/s | oneSmall | 40.7 | 40.7 | 50.1 |
| 1000 Mbit/s | oneLarge | 40.7 | 40.7 | 53.4 |
| 1000 Mbit/s | mixed | 40.7 | 40.7 | 54.4 |
| 1000 Mbit/s | all | 40.7 | 40.7 | 65.7 |
| 1000 Mbit/s | unknownAndMiss | 40.7 | 40.7 | 53.3 |

This example's source dominates equal independent links: always
projecting just destination metadata reduces bytes (3.80 to 1.96 MB)
but buys no modeled wall time there. Both summaries favor mostly
unchanged windows and low rates; with 1 Gbit/s and 25 ms RTT, changing
one tiny item can still lose to the extra round trip. With all items
changing, two-wave summary never wins against destination-only across
the model grid. Prefer today's no-wire cleanup (MA4898) first; request
measured shape/latency distributions before pursuing a negotiated
summary. Preserve current default and fallback contracts.
