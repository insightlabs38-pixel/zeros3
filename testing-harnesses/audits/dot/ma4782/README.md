# MA4782 complete: reused dispatch parsing saves five small LIST allocations

Use the already parsed dispatch query and parse error only for the
LIST route; signatures, unsupported-query checks and dispatch are
unchanged. Eight signed shapes, including duplicate options,
multipart precedence, URL-encoded delimiter and invalid filters,
returned identical status, headers and bodies normally and under
race. Malformed percent syntax retains its diagnostic.

Across 48 small LISTs, ordinary allocation counts moved from
5,960–5,964 to 5,716 (about five allocations per request).
Bytes moved from about 933 KB to 929 KB. Race confirmed the
allocation count. Ordinary elapsed did not improve reliably
(2/6 paired wins for the small list, 0/6 on zero rows).
This is a small allocation-only result, not an adopted default
or a presigned/auth query optimization. Multipart remains stock.
