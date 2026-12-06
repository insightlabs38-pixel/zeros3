# Patch manifest

Both exclusive candidates apply to preferred MA139 source SHA-256 `8bb5f6ce63dfe293ef13cd05474c2cf1597a2c2ebc1a0658856372c10b4bef1f`. They change only the prepared window limit while the existing adaptive option and a checkpoint are active. They do not touch any manifest, pack, lease, production deadline, pace or format rules.

- `patches/count-screen.patch` caps records at 16, retaining 8 MiB as before. Hash `745226d3873b77d972e465de9e4ded3a4160b96da3b585986711c59ffa17bbd4`; reconstructed source `b6ece14806f4285509554761d3cff3afc4bf99eea1cd47c735f3fc01c7440d9e`.
- `patches/byte-screen.patch` also caps the nominal logical bytes at 2 MiB, admitting a single larger record just as the original does. Hash `4691406b4e9e1ec177f0bc49f626333e33d343f4f65cb53ceb03eed48160cfae`; reconstructed source `0a9a00e4465d83787974b40e5f4c641bd11db7027cb9ca5fb8c6b3f165a31958`.

Both passed `git apply --check` and separately reconstructed the exact compiled sources. Build and experiment commands in METHOD.md; no branch-root file modifications.
