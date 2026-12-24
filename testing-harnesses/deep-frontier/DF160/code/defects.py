# defects.py WORKDIR: plants one defect at a time in a copy of the engine and expects TestDF160 to fail. From the repository root.
import os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
W, ONLY = sys.argv[1], sys.argv[2:]   # defects.py WORKDIR [NAME...]
D = {
 "FUA is ignored": ("if o.failed() == nil && o.flg&nbdFlagFUA != 0 {", "if false {"),
 "trim is not rounded inwards": ("off, end := (o.off+c.x.block-1)&-c.x.block, o.off+o.n", "off, end := o.off&-c.x.block, o.off+o.n"),
 "the head claims multi-conn": ("\t\tif t.gen > 0 {\n\t\t\tf |= nbdMultiConn", "\t\tif true {\n\t\t\tf |= nbdMultiConn"),
 "new clients join a failed session": ("if x.failed.Load() {", "if false {"),
 "the payload of a refused write stays in the stream": ("if o.typ == nbdCmdWrite {\n\t\t\t\tif _, err := io.CopyN", "if false {\n\t\t\t\tif _, err := io.CopyN"),
 "the socket closes before the volume is published": ("\t\tc.srv.detach(c.x) // before", "\t\tc.c.Close()\n\t\ttime.Sleep(20 * time.Millisecond)\n\t\tc.srv.detach(c.x) // before"),
 "a lost answer does not end the device": ("\t} else if method != http.MethodGet {\n", "\t} else if false {\n"),
 "the bound check wraps": ("off > uint64(c.x.size) || uint64(o.n) > uint64(c.x.size)-off", "off+uint64(o.n) > uint64(c.x.size)"),
 "explicit zeros are reported as holes": ("add(e.Len, nbdStateZero)", "add(e.Len, nbdStateHole|nbdStateZero)"),
 "a part marks the reply as complete too early": ("last := o.left.Add(-1) == 0", "last := o.left.Add(-1) <= 1"),
 "room is not returned after an unfinished payload": ("\t\t\tfree()\n\t\t\treturn err", "\t\t\treturn err"),
 "NO_HOLE makes a hole": ("if o.flg&nbdFlagNoHole != 0 {", "if false {"),
 "the socket is open to all": ("os.Chmod(tmp, 0o600)", "os.Chmod(tmp, 0o666)"),
 "clean stop does not wait for the volumes": ("\tcase <-done:\n\t\treturn\n\tcase <-ctx.Done():\n\t}\n\tn.mu.Lock()\n\tfor c := range n.conns {\n\t\tc.c.Close()\n\t}\n\tn.mu.Unlock()\n\t<-done", "\tdefault:\n\t}"),
}
src = open("zeros3.go").read()
def one(item):
    i, (name, (a, b)) = item
    if src.count(a) != 1: return f"{name}: the text occurs {src.count(a)} times"
    d = f"{W}/d{i}"; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    for f in ("go.mod", "zeros3_df160_test.go"): shutil.copy(f, d)
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    open(d + "/help_test.go", "w").write(HELP)
    r = subprocess.run("go test -vet=off -timeout 60s -run 'DF160' . 2>&1", shell=True, cwd=d, capture_output=True, text=True).stdout
    fails = sorted({l.split()[2] for l in r.splitlines() if l.startswith("--- FAIL")})
    why = "build failed: " + r[:300] if "[build failed]" in r else ", ".join(fails) or ("timed out" if "timed out" in r or "panic" in r else "NOT CAUGHT")
    shutil.rmtree(d); return f"{name}: {why}"
def cut(f, *names):   # top-level declarations: the helpers of other tests that this one uses
    t = open(f).read(); return "\n".join(re.search(rf"^(func|type) (\([^)]*\) )?{n}\b.*?^}}|^func (\([^)]*\) )?{n}\b[^\n]*}}$", t, re.S | re.M).group(0) for n in names)
HELP = "package main\nimport (%s)\n" % "\n".join(f'"{p}"' for p in ("context", "encoding/json", "math/rand/v2", "net/http", "net/http/httptest", "testing")) + "\n".join([
    cut("zeros3_test.go", "mustOK"), cut("zeros3_authority_test.go", "OpenStoreT"), cut("zeros3_df140_test.go", "df140Payload"),
    cut("zeros3_df149_test.go", "df149Small", "df149ID", "df149Session", "df149Reader", "df149Read", "df149Lab", "newDF149Lab", "call", "must", "refused")])
with ThreadPoolExecutor(2) as ex:
    for line in ex.map(one, enumerate((k, v) for k, v in D.items() if not ONLY or k in ONLY)): print(line, flush=True)
