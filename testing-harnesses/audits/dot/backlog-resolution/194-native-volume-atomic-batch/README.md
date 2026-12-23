# 194: Native local volume multi-edit transaction

Independent DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Existing native VolumeWriter already supports multiple edits in one generation, but CLI exposed one edit per invocation. Add volume apply, a bounded streaming batch of normal write/zero/discard/resize operations, using the unchanged exclusive CLI store lock, native single writer, optional expected generation and existing root commit. No new persistent format, network route, ownership mechanism or resource ceiling on total valid volume payload. A fixed 4096-byte textual command buffer and lazily allocated 1MiB data scratch bound parser/stream memory. A write streams precisely its declared byte count through existing checked VolumeWriter methods. Only explicit commit followed by EOF returns success to the existing edit/commit wrapper. Invalid/incomplete input cannot publish a new generation; as with ordinary failed volume writes, unreachable staged data may remain for native GC. No-op batch follows existing writer behavior.

Invocation:
  zeros3 volume apply -store DIR -expect GEN VOLUME < batch

Stream starts with ZS3VOLBATCH1 and newline. Decimal byte units. One command line at a time:
  write OFFSET LENGTH
followed immediately by LENGTH raw bytes then the next command; no extra separator beyond the command newline. Other lines are zero OFFSET LENGTH, discard OFFSET LENGTH, resize SIZE, and terminal commit newline followed by EOF. CLI help includes syntax. This is a local transient stream, not a new stored format. Existing single-edit commands remain unchanged.

Ordinary native test writes over2MiB of actual source bytes, combines partial explicit zeros, discard/hole, resize and second raw write; exactly one new generation, previous root immutable, exact full bytes/alloc extents after reopen. Seven independently invalid/incomplete inputs and stale expected generation all leave current root identity unchanged. Actual compiled CLI creates, applies raw batch, reads exact expected2MiB SHA cb8313e02db8c103850394ab09ef0643e5faf2de503af9a8419aae9b54e0f276, refuses incomplete input and keeps generation2.

Real ext4 64 sparse 4KiB edits:
| Arm | Root generations (including initial) | Median wall | Settled allocated bytes |
|---|---:|---:|---:|
|64 separate native writer commits|65|197.43ms|573440|
|one actual streamed batch commit|2|10.76ms|303104|

Both final volumes exact and deep after reopen. 18.35x wall throughput and 47.1% lower settled allocated bytes in this fixture, intentionally different historical semantics (one atomic generation versus keeping every intermediate edit). Not a universal latency claim.

Focused race validates ordinary batch and a32MiB stream paused after the existing native writer stages blocks, normal concurrent maintenance GC, then valid commit or late invalid command abort. Both final valid root and aborted range verified exactly; native deep proof clean. Producer identity and independent replay blob 73c1602d3603689fcab7c3473ec490531d4b1197 pass. CLI and focused race receipts included. Accepted independently. Future signed server batch route can reuse this local transaction logic but requires its own authenticated protocol/content budgets and qualification. No full gate, G1 claim or cumulative work.
