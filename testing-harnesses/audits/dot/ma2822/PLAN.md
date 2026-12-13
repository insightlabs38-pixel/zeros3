# MA2822: verify a raw payload in its already buffered view

Only test the no-callback/no-damage-callback full verifier. Hash the raw
record while it is borrowed from the existing stream buffer, then discard
its already buffered bytes. Do not change the original digest or record
header checks. Decode coded records as before, with the original scratch
size, allocating its payload buffer only when needed. The callback and
salvage scan lifetimes remain unchanged. No retained borrowed bytes.

Compare both file formats using narrow and dense raw packs, a compressed
control and a maximum-size final record. Require identical validated row
arrays and file IDs. Paired CPU and allocation are verifier-only figures.
No change to served reads, writing, block verification, or persistence.
