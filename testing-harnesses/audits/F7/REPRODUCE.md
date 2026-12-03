# Reproduce F7

Prerequisites: Go 1.27.0, a clone of the repository, curl with `--aws-sigv4`, python3. Everything runs on loopback
against disposable temp stores; nothing touches a real store or remote bucket.

```sh
SRC=6e2496619e7ff0a93f32c761176511223993fc01
git worktree add --detach /tmp/f7src $SRC
testing-harnesses/audits/F7/code/overlay.sh /tmp/f7src /tmp/f7.test   # copies code/*_test.go, builds the test binary
cd /tmp/f7src
```

F7-001 / F7-003 (DF24 same-process rot; JSON rows appended to $F7_RAW):

```sh
F7_RAW=/tmp/rot.jsonl /tmp/f7.test -test.run 'TestF7RotSameProcess$' -test.v
F7_RAW=/tmp/rot.jsonl F7_ROT_NOCC=1 /tmp/f7.test -test.run 'TestF7RotSameProcess$' -test.v
DF24_ROT_SAMEPROCESS=1 /tmp/f7.test -test.run 'TestDF24PlanCacheCannotHideRot$'      # DF24's own test: FAIL
DF24_ROT_SAMEPROCESS=1 ZEROS3_CHUNK_CACHE_MIB=0 /tmp/f7.test -test.run 'TestDF24PlanCacheCannotHideRot$'  # PASS
```

Expected (cache on): every content `ok`, fresh proofs `proof ok`, verify 0 issues; (cache off): the rotten base
`fail`, verify 1 issue, nothing else lost. Compare with `raw/rot_sameprocess.jsonl`.

F7-002 (feature fence fail-open), before and after the patch:

```sh
F7_RAW=/tmp/feat.jsonl /tmp/f7.test -test.run 'TestF7FeatureFloorTransientRead$' -test.v      # FAIL at the pin
git -C /tmp/f7src apply <repo>/testing-harnesses/audits/F7/patches/F7-002-feature-header-fail-closed.patch
go test -c -o /tmp/f7p.test . && /tmp/f7p.test -test.run 'TestF7FeatureFloorTransientRead$' -test.v   # PASS
<repo>/testing-harnesses/audits/F7/code/f7_regress.sh /tmp/f7p.test /tmp/f7src /tmp/regress.txt     # focused set
```

Residual-copy differential and fuzz (section C):

```sh
/tmp/f7.test -test.run 'TestF7ResidualRangedDifferential$' -test.v
go test -run '^$' -fuzz '^FuzzF7ResidualRanged$' -fuzztime 120s -parallel 3 .
```

Signed HTTP ranges on the real binary (section C):

```sh
go build -o /tmp/zeros3 .
F7_DUMP=/tmp/f7http/fix /tmp/f7.test -test.run 'TestF7DumpFixtures$'
ZBIN=/tmp/zeros3 W=/tmp/f7http N=150 <repo>/testing-harnesses/audits/F7/code/http_ranges.sh
F7_STORE=/tmp/f7http/store /tmp/f7.test -test.run 'TestF7StoreVersions$'
```

Expected: `ranges ok=2133 bad=0` for both passes, `verify` result OK, 6 version-3 delta records (`raw/http_ranges.txt`).
Port 19300 is used; set PORT to change it.
