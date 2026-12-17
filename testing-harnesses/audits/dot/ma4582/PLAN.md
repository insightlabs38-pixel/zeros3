# MA4582: signed physical range holdout for authenticated parity output
Reuse MA4570's genuine pack and existing output proof, but source
surviving helpers and parity with real signed range requests to a
local ZeroS3 S3 server. Measure narrow and full-stripe helper byte
and GET counts separately; prove exact outputs with the same raw
index and reject an independent wrong output certificate. Local
endpoint only, no persistent repair, WAN or independent-domain claim.
