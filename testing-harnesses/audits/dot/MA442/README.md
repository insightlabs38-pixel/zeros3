# MA442: defer the bitpatch source vector for raw-only ranges
Do not allocate the source cache until the first source COPY actually calls the loader. In a raw-only diagnostic fixture with 4,096 declared source records, exact native whole and short ranges fetched zero sources; the 4 KiB read allocated 139,360 → 41,056 B/op. The genuine GF2 authority and GF8 boundary tests passed. Nothing about frame checks or verification changes.

The COPY control kept the same allocation but was slower in the measured run. This implementation checks initialization on the inner COPY path, so keep it scoped; the separate alternative tests a one-time decision when selecting the frame. Apply to selected MA437 and use the older MA430 fixture and MA428/429 source helpers with the included native test.
