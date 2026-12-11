# Standalone validation and source provenance

MA1173 and MA1174 patches are independent; do not stack them by simply
applying both hunks to the same packCompressor declaration. Each uses
Go 1.27.0 and the same exact integrated DF69/70 engine blob. The generated
source stamps are included in each patch; unchanged producer sums are
checked separately from the full source fingerprint.

The portable-build runner expects each native lane's `run.exit=0` and
`reconstructed/zeros3.go` byte-identical to its local tested source. It
runs behind the same native execution lock and fingerprinted phase
receipts. A portable build only checks compilation and build metadata.
No arm64 execution or deployment is implied. Artifacts in this audit are
patches, generators, and raw text results, not binaries or raw payloads.
