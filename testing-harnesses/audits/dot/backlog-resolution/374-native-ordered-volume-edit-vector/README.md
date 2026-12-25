# 374: Ordered native volume edit vectors
Independent accepted DF149 backlog improvement on exact DF151 owner source blob 41fabe8c60e7769a411d3dde0321347790e42840, candidate a531131e031cee998e5698397522887fc70cc356. New opt-in API operation advertised by existing discovery because it is a distinct remote request contract, not a selectable storage format. Request uses existing authenticated native volume transport and body/admission budgets, exact full binary framing, same writer handle checks and ordinary edit/flush operations. It batches ordered writes, zeroes and discards; **not an atomic transaction**, may interleave with concurrent session calls. Entire framing and initially valid ranges checked before edits, ordinary success reports applied count, sequence and durable sequence; if later application/flush fails after a prefix, explicit PartialBatch receipt reports completed prefix and durable sequence. A lost response remains ambiguous like ordinary writes; no automatic retry/idempotence claim. Local offline atomic batch from earlier unit194 is distinct.

Actual owned native signed local server, mixed aligned/unaligned real ELF writes/zero/discard, same final flush, actual exact published full reads and deep store verification. Single local run, no remote latency claim.

| Edits | Sequential signed edit requests / wall incl final flush | Best grouped request count / wall |
|---|---:|---:|
| 64 |64 /16.72ms|1 /3.49ms|
| 256 |256 /48.20ms|1 /4.17ms|
| 1024 |1024 /173.51ms|16 /24.55ms|

1024 with 4 groups also25.45ms; framing adds <0.6% payload at maximum tested size. Exact per-edit sequence preserved and final native durable sequence. Input validation before mutation, read-only handle, native named operation behavior, actual controlled flush-failure receipt (two applied but only preceding seq1 durable; native recovery exact last acknowledged bytes) pass. Entire unchanged owner DF149 suite ordinary and race including process cuts, concurrent sessions, log damage, maintenance and CLI all passed. Compiled producer identity, exact zero-fuzz patch replay and candidate byte comparison pass. This is independently qualified, not cumulative.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 a04c01d7307b0f8efde19eeec253308ff2ea31511d20b253674c36af68b0e944, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
