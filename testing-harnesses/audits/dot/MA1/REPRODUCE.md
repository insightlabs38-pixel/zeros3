# Reproduce MA1

Use Go 1.27.0 and a disposable detached checkout at `48f26a382e7d17e25d8c103a8df2f68284f38b4a`. Keep this evidence tree outside that checkout. Set `d` to an absolute scratch directory whose detached checkout is `$d/exp`, and `a` to the absolute directory containing this README.

```bash
cd "$d/exp"
cp "$a/code/ma1_probe_test.go" .
go test -c -o "$d/ma1-base.test" .
for v in path decode; do
  git show HEAD:zeros3.go > zeros3.go
  git apply --check "$a/patches/ma1-$v.patch"
  git apply "$a/patches/ma1-$v.patch"
  git diff -- zeros3.go | cmp - "$a/patches/ma1-$v.patch"
  go test -c -o "$d/ma1-$v.test" .
  go build -o "$d/ma1-$v-engine" zeros3.go
  go vet zeros3.go
done
bash "$a/code/ab.sh" "$d" "$d/ma1-ab.txt"
for v in base path decode; do
  "$d/ma1-$v.test" -test.v -test.timeout 90s -test.run '^Test(MA1HelpersEquivalent|CAS_|CASBatch_(PublicationBarrier|ConcurrentWritersOfOneDigest|ExistingChunksInAnyTierStageNothing)|CASShardDirs_|Manifest_|Journal_(CreateBucketReplay|PutObjectRootReplay|MultiFrameReplay)|.*BinaryManifest)'
done
```

Output checks must include the exact baseline commit and toolchain; independent candidate diffs must never be layered for the measurements above.

Before integration, refresh the generated source map with the live branch tool and rerun that gate. These independently applied experiment patches intentionally contain only measured helper changes, so the embedded line-number map shifts.
