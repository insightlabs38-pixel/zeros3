# Patch manifest

Base: MA137 preferred source, SHA-256 `9bca9fdc6a23cc945863bee0b6d84d4251ff7c7c4483487ff489ac3cad505927`. Changes only the in-memory writer/buffer lifecycle in local experimental zeros3.go; unchanged pack bytes, record ordering, proof and synchronization policy.

- `patches/credit-and-lease.patch`: qualified experimental comparison, not selected/default recommendation. Patch SHA-256 `37610f3de617aac87df2c61c5095f67ad881088bf9abfec67b819315f5e0b86a`; reconstructed source `970a7a00b11e35b0d125e46f36ae0d19ad90f36cd81d238abdba2d106f5a9d46`. Mode controlled by test-only init; the isolated patch itself uses per-buffer credits as default.
- `patches/resident-credit-screen.patch`: earlier credit-only screen, compiled and mechanically reproduced. Patch SHA-256 `4e753ae33b1d38e2730f01dda26199eda54d30877a3a630c33203a87eaa001b7`; reconstructed source `f2956507169f1256347f68e14ac98169d4d6bacfbe734b553dba1849b2fceecc`. Mutually exclusive with combined patch. Full native qualification applies to the combined comparison patch, not independent versions.

Both apply cleanly to the recorded base in an isolated directory and reproduce the tested source byte-for-byte. There are no Go dependencies or new disk features.
