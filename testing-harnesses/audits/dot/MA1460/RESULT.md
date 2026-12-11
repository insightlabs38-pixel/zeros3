# MA1460: compact metadata sizing and single-chunk allocation on real signed reads

Native signed GET, ranged GET and HEAD used a real store with the manifest cache disabled. 5,280 valid responses matched exact bodies and expected headers. Instrumentation confirmed one binary manifest load per request; wide range reads bypassed the single-chunk arm. The initial synthetic HTTP fixture needed a real RequestURI and was corrected before collecting results.

Sizing the text slab alone saved about 48 bytes per ordinary request with no change in allocation count. Embedding the one-chunk digest/end storage in the served structure removed two allocations per small request, but the larger allocation size class added about 18–24 allocated bytes on its own. The combined ordinary lanes saved 24–30 bytes; metadata-heavy whole reads used about 20 more bytes while making two fewer allocations. Timing was mixed across arms and brackets.

Keep both mechanisms as measured candidates, not a broad GET speed claim or a new cache default. This is the cache-miss path; warm served-cache entries need neither parse.
