# Independent native patch #273: exact compact journal suffix projection
Exact DF187 owner. Uses the existing full compact PUT decoder directly and consumes its validated digest instead of materializing predecessor hex text and encoding/decoding the new digest. Legacy JSON and multipart paths unchanged; no format or validation changes.
Actual 12,288 journal updates each of legacy JSON, compact v1 and compact v2. Final paired compact-v1 allocation 13.85→9.65 MB, allocations 127351→73975; compact-v2 13.36→9.16 MB, allocations 106806→53430. Median compact-v2 suffix wall 14.17→7.16 ms, compact-v1 16.35→13.57 ms, legacy allocation essentially unchanged. Exact root references, order, flags, native similarity refresh and full generation, native deep. Focused normal, race, producer identity and no-fuzz exact source replay passed; not an entire authority gate.


Exact original historical artifact sha256: dc2ffe8987bee6dacb6cfbac4a88792f375865840609069ead53b729f731b505. Independent study or checkpoint; not a cumulative patch.
