# MA4650: hash-only verification for an ordinary remote pack

Clean DF119/120 patch retains all signed transport, size and full
SHA-256 checks and does not accumulate a trailer for an individual
pack. A genuine bundle still uses its exact old trailer writer and
member checks. Every stream attempt initializes a fresh hash.

A real signed relay cut the first response short with its full
declared length. The second response verified in both the ordinary
pack and genuine bundle cases, reporting exactly one retry and one
successful full proof in ordinary and race. This check plus eight
existing DF119/DF38 owner groups passed in each mode, both Linux
builds, one stamp and exact inverse.

[MA4610](../ma4610/README.md) provides the independent allocation
control (38.0→1.91 MB combined process memory over six individual
pack proofs at the same bytes). No WAN timing inference. MA4652
qualifies the separate bundle-only ring; do not stack their stamps.
