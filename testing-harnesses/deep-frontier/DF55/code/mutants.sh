#!/usr/bin/env bash
# DF55 mutants: each applies one python replacement to zeros3.go, runs the named tests, expects FAIL, restores.
# usage: code/mutants.sh OUTFILE   (repository root; restores zeros3.go after each mutant)
set -u
out=$1; : >"$out"
keep=$(mktemp); cp zeros3.go "$keep"
mut() { # NAME TESTS OLD NEW
  python3 - "$3" "$4" <<'PY'
import sys
s=open('zeros3.go').read(); old,new=sys.argv[1],sys.argv[2]
assert s.count(old)==1, ('mutant site not unique', s.count(old)); open('zeros3.go','w').write(s.replace(old,new))
PY
  if go test -count=1 -run "$2" . >/dev/null 2>&1; then r=SURVIVED; else r=KILLED; fi
  echo "$1 $r ($2)" | tee -a "$out"; cp "$keep" zeros3.go; }
mut M1-empty-versionid 'TestDF55ObjectVersionIDRefused' 'if len(vs) != 1 || vs[0] != "null" {' 'if len(vs) != 1 || vs[0] != "null" && vs[0] != "" {'
mut M2-no-subresources 'TestDF55UnsupportedSubresourcesRefused' '	for _, name := range names {
		if _, ok := q[name]; ok {' '	for _, name := range names[:0] {
		if _, ok := q[name]; ok {'
mut M3-malformed-dispatched 'TestDF55MalformedQueryRefused' '	if parseErr != nil {
		return "InvalidArgument", "malformed query string: " + parseErr.Error()' '	if false {
		return "InvalidArgument", "malformed query string: " + parseErr.Error()'
mut M4-seal-fail-ignored 'TestDF55OfflineSealFailureFails' '		if n := m.nSealFails.Load(); n > 0 {' '		if n := m.nSealFails.Load(); n > 1<<40 {'
mut M5-emfile-as-internal 'TestDF55ResourceLimitNotCorruption' '	return errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENFILE) || errors.Is(err, syscall.ENOMEM)' '	return false'
mut M6-release-not-idempotent 'TestDF38ReleaseAndInitCrashes' '		if _, released := slices.BinarySearchFunc(g.Released, id,' '		if _, released := slices.BinarySearchFunc(g.Released[:0], id,'
mut M7-staging-no-age 'TestDF55AbandonedPackStagingRemovedAtOpen' 'fi.Mode().IsRegular() && fi.ModTime().Before(cutoff) &&' 'fi.Mode().IsRegular() &&'
mut M8-prove-without-verify 'TestDF55DeepVerifyPayloadIndependentOfRemoteCache' '		_, _, errs[k] = verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, true)' '		_ = k'
mut M9-no-invalidate 'TestDF55DeepVerifyPayloadIndependentOfRemoteCache|TestDF55DeepVerifyWarmMemoryCache' '					rs.invalidate(b.side.Key, b.side.Offset, b.side.Size)' '					_ = rs'
mut M10-budget-leak 'TestDF55ScanBudgetBounded' '	remoteScanHeld.Add(-w.charge)' '	remoteScanHeld.Add(-w.charge + 1)'
mut M11-no-seed 'TestDF55DeepVerifyFewGetsAndExact' '					st.seed(b.side.Key, b.side.ObjectSize, b.side.Offset+at, seg[:k])' '					_ = st'
mut M12-no-disk-seed 'TestDF55DeepVerifySeedsDiskCache' '			r.disk.put(name, idx, p.data)' '			_ = name'
mut M13-ballast-never-released 'TestDF55SpaceBallastLifecycle' '		s.releaseBallast("maintenance needs room to seal and collect")' '		_ = avail'
mut M14-manifest-no-fds 'TestDF55ManifestReadsReuseDescriptors' '	h := &packHandles{fds: &s.fds}
	data, err := s.loadManifestBytesH(id, wantSHA, h)' '	h := &packHandles{fds: nil}
	data, err := s.loadManifestBytesH(id, wantSHA, nil)'
mut M15-window-gap-download 'TestDF55ForwardReaderAnyOrder|TestDF55ScanWindow' '	if off-r.pos > remoteScanWindow && !r.f.cur.covers(off) && !r.f.next.covers(off) {' '	if off-r.pos > 0 && !r.f.cur.covers(off) && !r.f.next.covers(off) {'
cp "$keep" zeros3.go; rm -f "$keep"
