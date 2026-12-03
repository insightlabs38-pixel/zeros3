# Prices used by P2 (fetched 2026-12-03 ~08:28 UTC through the session proxy)

Inputs, not recommendations. aws.amazon.com and developers.cloudflare.com
were unreachable from this session, so no AWS or R2 price is used.

| Source page | sha256 of fetched HTML | Values used |
| --- | --- | --- |
| https://cloud.google.com/storage/pricing | b7d81d6871668d8e03bd5b10c9c88407979f01d60da6cfe07f78c05efed4ca1d | Standard storage $0.000027397 per GiB-hour (first regional table, x730 h = $0.0200/GiB-month); Nearline $0.000013699 per GiB-hour; Class B operations (flat namespace) $0.0004 per 1,000 (Standard), $0.001 per 1,000 (Nearline); data transfer to worldwide destinations excluding Asia and Australia, 0-10 TiB, $0.12 per GiB; retrieval Nearline $0.01 per GiB |
| https://www.backblaze.com/cloud-storage/pricing | 10492b90a40fd64a83758c60412d7d95b1d7f626a672507caf418edb35b62ac4 | B2 from $6.95 per TB-month; "Free transactions"; free egress up to 3x average monthly storage, then $0.01 per GB |

In-region GCS reads are modeled with zero per-byte transfer charge (an
assumption about same-location reads, not a quoted price). Page text excerpts
were extracted with code/p2_economics.py's companion one-liner in REPRODUCE.md.
