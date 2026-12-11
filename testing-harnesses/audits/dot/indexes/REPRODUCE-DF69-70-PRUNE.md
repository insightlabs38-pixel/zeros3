# Reproduce the DF69/70 prune patches without Dot's workspace

Use Go 1.27 and a disposable detached Git worktree. These artifacts
are alternatives, not instructions to accumulate cumulative patches.
Tests use only temporary local stores. All work below stays outside
any normal checkout.

From a clone with the audit objects available:

```bash
root="$(mktemp -d)"
git worktree add --detach "$root/src" 08fcb4bc81baa544ca6de6cd497847a66afe47a3
mkdir "$root/tmp"
repo="$(git rev-parse --show-toplevel)"
prefix=testing-harnesses/audits/dot
cd "$root/src"
git hash-object zeros3.go
# a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
```

Pick one immutable, commit-pinned row and apply it to a clean worktree.

| Batch | Receipt commit | Cumulative patch in batch directory | Added focused test file |
|---|---|---|---|
| MA1315 | `d66f2c029764b3c3b9a493a331cb5167a273e34a` | `prune-memo-no-copy-df6970.patch` | `ma1315_test.go` |
| MA1317 | `265e36f6d41af9176fcab0d1dae421fbd6e48c83` | `borrowed-prune-frame-buffer-df6970.patch` | `ma1317_test.go` |
| MA1325 | `558522457f7e199626bb3181e828bcc4f460ff24` | `prune-overlay-prefix-df6970.patch` | `ma1325_test.go` |
| MA1326 | `b63093a09d17ff048f11b3b413ac5be4325b6045` | `typed-live-prune-frame-df6970.patch` | `ma1326_test.go` |
| MA1327 | `ecca261cbd2023b8c14293591f63bd71a134f8ca` | `projected-prune-removal-df6970.patch` | `ma1327_test.go` |

For example, to reproduce MA1326:

```bash
receipt=b63093a09d17ff048f11b3b413ac5be4325b6045
batch=MA1326
patchfile=typed-live-prune-frame-df6970.patch
testfile=ma1326_test.go
git -C "$repo" show "$receipt:$prefix/$batch/$patchfile" | patch --batch --fuzz=0 -p1
git -C "$repo" show "$receipt:$prefix/$batch/$testfile" >"$testfile"
git -C "$repo" show "$receipt:$prefix/$batch/raw/source-pins.txt"
sha256sum zeros3.go
selection="$(git -C "$repo" show "$receipt:$prefix/$batch/run.sh" |
  sed -n "s/^selection='\(.*\)'$/\1/p")"
test -n "$selection"
go test -short -v -run "$selection" -count=1
go test -race -short -v -run "$selection" -count=1
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o "$root/zeros3-$arch" zeros3.go
done
```

The source SHA must match before interpreting test results. Do not
restamp a published patch. For an additive patch, first verify the
exact predecessor from the batch's `raw/addon-source-pins.txt`.
`run.sh` is the original native experiment recipe rather than a
requirement for this shorter clean-worktree verification.

## Integrated DF71/72

On the newer exact base, use the same detached procedure with these
substitutions rather than applying any DF69/70 cumulative patch:

- Detached revision: `7f46a23d99a45afe261c205eeb7067023cfeaf32`.
- Input source blob: `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
- Receipt: `4e5374a9f6b6820329b369c356eb513a3460907c`, batch `MA1332`.
- Patch: `combined-prune-decode-df7172.patch`; test: `ma1332_test.go`.
- Expected patched SHA-256:
  `94171fba459a6195be4243babb48f3199cf6029fda3609035c896ee05a15aff4`.

The embedded selection adds actual DF71 mixed/compact stores and DF72
compression behavior. This qualified compatibility and the resulting
engine bytes; it is not a cross-revision timing comparison.
