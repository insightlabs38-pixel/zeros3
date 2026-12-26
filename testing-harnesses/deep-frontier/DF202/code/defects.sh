#!/usr/bin/env bash
# defects.sh WORK: one test binary with every planted defect behind an environment variable, from a disposable copy of
# the tree, and what catches each. "names" needs a file system that folds case: it is run in the guest (raw/defects.txt).
set -euo pipefail
top=$(git rev-parse --show-toplevel); w=$(realpath -m "$1"); rm -rf "$w/src"; mkdir -p "$w/src"
cd "$top"; cp go.mod zeros3.go *_test.go "$w/src"; ln -s "$top/testdata" "$w/src/testdata"; cd "$w/src"
python3 - <<'P'
s = open("zeros3.go").read()
def rep(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)
rep('	if goos == "darwin" {\n		return 4, 3\n', '	if goos == "darwin" && defect != "whences" {\n		return 4, 3\n')
rep('	if goos != "linux" {\n		return linuxCalls{}', '	if goos != "linux" && defect != "numbers" {\n		return linuxCalls{}')
rep('func hostKeepsNames(dir string, count map[string]int) error {\n', 'func hostKeepsNames(dir string, count map[string]int) error {\n	if defect == "names" {\n		return nil\n	}\n')
rep('func rsPutBack(out string) error {\n', 'func rsPutBack(out string) error {\n	if defect == "putback" {\n		return nil\n	}\n')
rep('		n = strings.TrimSuffix(n, rsReplaced)\n', '		if defect != "debris" {\n			n = strings.TrimSuffix(n, rsReplaced)\n		}\n')
rep('			last[copy(last[:], b)] = 1\n', '			if n := copy(last[:], b); defect != "length" {\n				last[n] = 1\n			}\n')
rep('	if _, c = bits.Sub64(h2, 3, c); c == 0 {', '	if _, c = bits.Sub64(h2, 3, c); c == 0 && defect != "modulus" {')
rep('	if hostCalls.listxattr == 0 { // as on a file', '	if hostCalls.listxattr == 0 && defect != "xattrs" { // as on a file')
rep('	if hostCalls.fdatasync == 0 {', '	if hostCalls.fdatasync == 0 && defect != "datasync" {')
rep('func linuxDevice(goos string, dev uint64) uint64 {\n', 'func linuxDevice(goos string, dev uint64) uint64 {\n	if defect == "devices" {\n		return dev\n	}\n')
s += '\nvar defect = os.Getenv("DF202_DEFECT")\n'
open("zeros3.go", "w").write(s)
P
go test -c -vet=off -o "$w/defects.test" .
for d in none whences numbers putback debris length modulus xattrs datasync devices; do
	x=$d; [ $d = none ] && x=
	if out=$(DF202_DEFECT=$x "$w/defects.test" -test.run 'TestDF202[^C]' 2>&1); then echo "$d: passes"; else echo "$d: caught by $(grep -oE '^--- FAIL: \w+' <<<"$out" | cut -d' ' -f3 | tr '\n' ' ')"; fi
done
