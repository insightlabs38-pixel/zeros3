# MA3988: ZN7 window lifetime across one signed read
DF110 direct-range mode decodes only overlapping windows, but the
object reader emits 256 KiB pieces and each ReadRange creates a
fresh decode session. Test reuse of verified windows only inside
the existing single request-owned locked body, using the same
16 MiB cap and a fresh resolver/session per piece. Whole path
untouched. No cross-request buffers, new trust or layout changes.
Use valid generated inert BF16 histories and actual signed tiny,
edge, 1 MiB and wide ranges without fallback. Count decoded
windows, payload/base bytes, retained window bytes and allocation,
and prove the next independent signed request does the same work.
