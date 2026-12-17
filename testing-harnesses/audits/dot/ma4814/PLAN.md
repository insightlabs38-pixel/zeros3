# MA4814: buffered key inventory without allocating ignored row strings

Separate from streaming MA4812. Keep the whole exact stock
response read, including declared size, error/retry opportunities
and original bytes for any stock fallback. Only replace typed
materialization of unused row strings with kind-checking fields
under the same standard-library top-level decoder. Rows keep key
and typed int64 size; still check type of discarded strings
including null. On compact parse error use original struct JSON
decode on same bytes to preserve existing error and compatibility.

Test duplicate/reordered/unknown fields, null and malformed
JSON, wrong discarded types, wrong typed size, exact order and
keys, both normal/race. Price warm synthetic 40k and 150k row
inventories vs two known-length stock arms. No production or
HTTP integration yet and no claim that retained-heap delta is
RSS or a full restore cost.
