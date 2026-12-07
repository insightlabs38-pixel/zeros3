#!/usr/bin/env python3
"""DF50 mutants: each edit is applied to zeros3.go alone, the DF50 tests run (TestDF45ProducerIdentity excluded:
every edit moves the source digest), and a mutant is killed when a test fails. usage: python3 -I mutants.py OUT"""
import subprocess, sys, shutil
OUT = sys.argv[1]
M = {
 "M1 chunk purge keeps untagged": ("if _, dead := set[e.tag]; dead || e.tag == ([32]byte{}) || e.agen != agen || !stored(e.key) {", "if _, dead := set[e.tag]; dead || e.agen != agen || !stored(e.key) {"),
 "M2 prune retires nothing": ("\t\t\tfor _, sha := range c.gone {\n\t\t\t\ts.retired.note(sha)", "\t\t\tfor _, sha := range c.gone[:0] {\n\t\t\t\ts.retired.note(sha)"),
 "M3 retirement ignores the current root": ("\t\t} else if cur != nil {\n\t\t\tlive[cur.manifestSHA256] = true", "\t\t} else if cur != nil && false {\n\t\t\tlive[cur.manifestSHA256] = true"),
 "M4 chunk insert ignores the ring": ("\tif c.retired.has(tag) {\n\t\treturn\n\t}\n\tcp := bytes.Clone(data)", "\tif false && c.retired.has(tag) {\n\t\treturn\n\t}\n\tcp := bytes.Clone(data)"),
 "M5 manifest purge removes nothing": ("\t\t\tif e := sh.m[k]; e != nil {\n\t\t\t\tsh.removeLocked(e)\n\t\t\t}\n\t\t}\n\t\tsh.mu.Unlock()", "\t\t\tif e := sh.m[k]; e != nil && false {\n\t\t\t\tsh.removeLocked(e)\n\t\t\t}\n\t\t}\n\t\tsh.mu.Unlock()"),
 "M6 program purge keeps retired": ("if _, dead := set[e.tag]; dead || e.tag == ([32]byte{}) || e.agen != agen {\n\t\t\tc.unlink(e)", "if e.tag == ([32]byte{}) || e.agen != agen {\n\t\t\tc.unlink(e)"),
 "M7 guard always trusted": ("if !ok || !rgSourceVerified() {", "if !ok {"),
 "M8 digest ignores literals": ("\t\th.Write(append(b, lit...))", "\t\th.Write(b)"),
 "M9 chunk purge keeps the epoch": ("\tc.epoch.Add(1)\n\tfor i := range c.shards {\n\t\tsh := &c.shards[i]\n\t\tsh.mu.Lock()\n\t\tsh.gen++", "\tfor i := range c.shards {\n\t\tsh := &c.shards[i]\n\t\tsh.mu.Lock()\n\t\tsh.gen++"),
 "M10 program admission ignores the generation": ("\tcase p != nil && gen != c.gen:", "\tcase false:"),
 "M11 compaction purges wholesale": ("func (s *Store) compactLive(live *liveSet, opt compactOptions) (CompactResult, error) {\n\tdefer s.purgeServingCaches()", "func (s *Store) compactLive(live *liveSet, opt compactOptions) (CompactResult, error) {\n\tdefer s.purgeReadCaches()"),
 "M12 prune retires kept digests": ("\t\t\tif !live[sha] || sha == ([32]byte{}) {", "\t\t\tif true || sha == ([32]byte{}) {"),
 "M13 program insert ignores the ring": ("\trefuse := p != nil && c.retired.has(tag)", "\trefuse := false && c.retired.has(tag)"),
 "M14 chunk purge ignores the authority generation": ("dead || e.tag == ([32]byte{}) || e.agen != agen || !stored(e.key) {", "dead || e.tag == ([32]byte{}) || !stored(e.key) {"),
 "M15 chunk purge ignores presence": ("dead || e.tag == ([32]byte{}) || e.agen != agen || !stored(e.key) {", "dead || e.tag == ([32]byte{}) || e.agen != agen {"),
 "M16 program purge ignores the authority generation": ("dead || e.tag == ([32]byte{}) || e.agen != agen {\n\t\t\tc.unlink(e)", "dead || e.tag == ([32]byte{}) {\n\t\t\tc.unlink(e)"),
}
src = open("zeros3.go").read()
shutil.copy("zeros3.go", OUT + ".orig")
res = []
try:
    for name, (old, new) in M.items():
        assert src.count(old) == 1, (name, src.count(old))
        open("zeros3.go", "w").write(src.replace(old, new))
        p = subprocess.run(["go", "test", "-count=1", "-run", "^TestDF50", "."], capture_output=True, text=True)
        fails = sorted({l.split()[2] for l in p.stdout.splitlines() if l.startswith("--- FAIL")})
        res.append(f"{name}\t{'KILLED' if p.returncode else 'SURVIVED'}\t{' '.join(fails) or p.stdout[-200:].strip()}")
        print(res[-1], flush=True)
finally:
    open("zeros3.go", "w").write(src)
open(OUT, "w").write("\n".join(res) + "\n")
