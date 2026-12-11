# LR459: reusing staged bytes without substituting a remote durability proof

- [ByteTier, FAST 2027 prepublication, sections 3–4](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf):
  DataCache serves both immediate access and background write application.
  Its cost includes data/cache occupancy until the apply phase, so it
  controls that interval with size and age. The ZeroS3 experiment should
  borrow only bytes a current attempt already owns; open-ended retained
  snapshots are a separate hypothesis, not a prerequisite.
- [AITurbo, FAST 2026, sections 3–4](https://www.usenix.org/system/files/fast26-hao.pdf):
  grouped source knowledge informs scheduling and staged reuse. Its
  checkpoint buffering can take a durability tradeoff that ZeroS3's
  stub publication cannot. The transferable experiment is overlap only:
  compare same-proof late and overlapped work, without moving authority.
- [LogDrive, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/vickers):
  separates durable data from sequencing. Its quorum/durability model
  does not translate to ZeroS3's single-store remote offload. It reinforces
  a local design boundary: originating an upload, proving the remote
  bytes, and publishing the local pointer are distinct operations.
- [Amazon S3 checksum types](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html):
  single PUT checksums can cover the object; a multipart composite SHA
  covers part checksums and is not the ordinary SHA-256 of the full byte
  stream. A provider endpoint's metadata is also not an independent
  download. Do not substitute S3-compatible headers for current readback.
  AWS's [signed trailer protocol](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-streaming-trailers.html)
  is directional future reading, not a wire change in this campaign.

Linked tests: [MA1274](../MA1274/RESULT.md) demonstrates sidecar view reuse;
[MA1276](../MA1276/RESULT.md) distinguishes kernel-accounted reads from
logical file passes; [MA1278](../MA1278/RESULT.md) prices in-flight body
retention; [MA1279](../MA1279/RESULT.md) checks representation and exact
hash equivalence. No remote capability assumption is added.
