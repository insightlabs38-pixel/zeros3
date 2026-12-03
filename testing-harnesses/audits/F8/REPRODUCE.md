# F8 reproduction

Disposable scratch only. Root is needed for E1 `eacces` (setpriv), E9 and the DF26 tests (tmpfs mounts).

```sh
# binaries (detached worktrees, Go 1.27.0)
git worktree add --detach /tmp/f8src a477f50 && (cd /tmp/f8src && go build -o /tmp/f8bin/zeros3-a477 .)
(cd testing-harnesses/audits/F8/code/faultproxy && go build -o /tmp/f8bin/faultproxy .)
cd testing-harnesses/audits/F8/code
export ZBIN=/tmp/f8bin/zeros3-a477          # PBIN defaults to $(dirname $ZBIN)/faultproxy

# E1  F8-001 (variants eacces | nosidecar | magic); GRACE=default WAIT=960 for the default grace
W=/tmp/f8w/e1 ./e1_collect_failopen.sh magic
# E2  F8-002
W=/tmp/f8w/e2 ./e2_fscopy_backup.sh
# E3  faults: lostput badread storm killoffload killrecall killcollect
W=/tmp/f8w/e3 ./e3_faults.sh killrecall
# E5 / E6 economics (metering proxy); E9 ENOSPC (FULLDIR = an empty small tmpfs, FREE = bytes left)
W=/tmp/f8w/e5 ./e5_economics.sh
W=/tmp/f8w/e6 ./e6_bundle_dead.sh
mount -t tmpfs -o size=40m tmpfs /tmp/f8full && W=/tmp/f8w/e9 FULLDIR=/tmp/f8full FREE=4096 ./e9_diskfull.sh
```

Use a fresh `W` per run and distinct `BPORT`/`LPORT`/`PPORT` when running in parallel. E4, E7, E8 and E10
are short command sequences recorded verbatim at the top of their raw files.

Patch (see patches/README.md):

```sh
git worktree add --detach /tmp/f8p a477f50 && cd /tmp/f8p
git apply --check .../patches/F8-001_collect_fail_closed.patch && git apply .../patches/F8-001_collect_fail_closed.patch
go test -count=1 -run 'TestF8|TestDF22Remote|FuzzDF22|TestDF23Remote|TestDF23NativeRemoteSpans|TestDF23DiskCache' .
```

Expected outputs are the files in raw/ (paths there are written as `$W`).
