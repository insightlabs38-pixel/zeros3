# LR581: diverse holdouts for the exact cache-fit gate

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`, signed normal-object ranges, CDC and repacked 32 KiB restart blocks. Inputs are an actual Go compiler SSA source-directory tar and the actual shipped Linux amd64 `gofmt` executable, not two views of the same engine source. Test-only guard. All 3,840 signed bodies were exact over five interleaved pairs per cell.

| Fixture/width | Tight cache, repeated bytes stock → guard | File calls | Handler median ms |
|---|---:|---:|---:|
| Go SSA source tar, 4 KiB | 301,069 → 87,240 | 14 → 24 | 4.23 → 0.87 |
| Go SSA source tar, 48 KiB | 310,140 → 147,347 | 14 → 24 | 4.03 → 1.48 |
| gofmt ELF, 4 KiB | 706,803 → 213,277 | 12 → 24 | 5.28 → 1.81 |
| gofmt ELF, 48 KiB | 706,803 → 409,227 | 12 → 24 | 5.14 → 3.51 |

At the 8 MiB control, repeated file bytes and calls were identical pairwise. ELF became fully warm; source stayed at four calls on two not-retained records, so the roomy cache is not universally a zero-read lane. The break-even at an illustrative 1 Gbit/s was 0.130–0.329 ms of fixed overhead per extra file call across the tight-cache final bursts; see LR580 for assumptions. These are returned file bytes, not physical disk traffic.

To reproduce, take the Linux amd64 Go 1.27.0 distribution. From its `src/cmd/compile/internal/`, GNU tar the `ssa` directory with `--sort=name --mtime=1970-01-01 --owner=0 --group=0 --numeric-owner` to `../tmp/source-a`. Copy its unmodified `bin/gofmt` to `../tmp/source-b`. Check the recorded SHA-256 in `raw/input.log`. Apply `test-only.patch` and add `lr581_test.go` to the pinned full root test package; `go test -short -v -count=1 -run '^TestLR581DiverseBlockedHoldout$'`. Keep the test toggles serial.
