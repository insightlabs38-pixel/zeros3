# MA1543: avoid rebuilding stable S3 URL prefixes and range strings

Extracted the repository's actual URL builder and compared
precomputed object roots and a stack/AppendInt formatter independently.
960 request/URL cases checked: IPv4/IPv6 and scheme/endpoints,
nested and escaped prefixes, queries and valid nonoverflowing ranges.
The exact request URL and Range value match in all cases.

Small assembly bench around `http.NewRequest`, not end-to-end:
no-query stock 1,263 B / 11 allocations → 1,071 B / 7 for both
changes. With query, 1,455 B / 12 → 1,103 B / 7. Prefix-only
saves most allocation bytes; format-only sometimes varies in wall
time. Next check real SigV4 and request execution overhead before
qualifying a patch.
