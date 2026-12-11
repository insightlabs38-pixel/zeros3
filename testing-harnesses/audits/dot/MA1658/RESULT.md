# MA1658 | Qualified combined DF77/78 startup patch

Pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416` (engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`). Apply this patch in place of stacking MA1646, MA1655 and MA1652. No format, defaults or verification changes.

1. Reuse one keyed unit verifier per segment and one owner journal compare buffer.
2. Stage large validated entry lists in bounded blocks; flatten once into the exact size.
3. Limit the duplicate-resolution map to candidates from actual repeated filter slots. Final equality still uses full digest and retains the earliest repeated-digest cutoff.

Seven focused tests, six race tests, Linux amd64 and arm64 builds. Tests preserve exact publication units, duplicate order, signed reopen, and one-barrier writer selection. Producer checksums were unchanged; the sole source seal was refreshed. Applying the patch with zero fuzz reproduces the tested source byte for byte.

[MA1657](../MA1657/RESULT.md) provides separate stock-controlled portfolio measurements. The dense cases allocated about 38% fewer cumulative bytes; the mixed-width cases allocated 5–15% fewer. Do not infer cold-read or whole-workload gains.
