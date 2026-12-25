#!/usr/bin/env python3
"""DF186: planted defects. defects.py REPO WORKDIR: a copy of the package gets every defect behind a switch, is compiled once,
and the DF186 tests run once for each. A defect that no test notices is printed as MISSED."""
import os, re, shutil, subprocess, sys, concurrent.futures as cf
repo, work = sys.argv[1:3]
D = [  # name, old text, new text; MUT(name) is true when the defect is on
 ("delete gives nothing back", "budgetVec{budBytes: -cur.size, budObjects: -1}, false", "budgetVec{budBytes: -cur.size * MUTN, budObjects: -MUTN}, false"),
 ("a failed group keeps its room", "e.sc.held.sub(e.held)\n", "if ok || !MUT {\ne.sc.held.sub(e.held)\n}\n"),
 ("a commit leaves the hold", "			if h != nil {\n				h.drop()\n			}\n		}\n		have.add(more)", "			if h != nil && !MUT {\n				h.drop()\n			}\n		}\n		have.add(more)"),
 ("prune is not charged", "budget.plan(e.Bucket, e.Key, budgetVec{budRetained: -bytes}, true, nil, true)", "if !MUT {\nbudget.plan(e.Bucket, e.Key, budgetVec{budRetained: -bytes}, true, nil, true)\n}"),
 ("commits during an attach are lost", "n != nil && ok {", "n != nil && ok && !MUT {"),
 ("reservations are ignored", "|| i != budUnique && sc.used[i]+sc.held[i]+need <= sc.max[i]", "|| i != budUnique && (sc.used[i]+sc.held[i]+need <= sc.max[i] || MUT && sc.used[i]+need <= sc.max[i])"),
 ("a commit ignores its own hold", "more[i] = max(0, d[i]-have[i])", "more[i] = max(0, d[i]-have[i]*MUTN)"),
 ("commits during a scan are lost", "sums[sc], sc.nextSince, sc.nextShrunk", "sums[sc], sc.nextSince*MUTN, sc.nextShrunk"),
 ("bytes are not added between scans", "sc.since += d[budUnique]", "if MUT {\nd[budUnique] = 0\nsc.used[budUnique] = sc.measured\n}\nsc.since += d[budUnique]"),
 ("a prune does not date the measurement", "sc.shrunk, sc.nextShrunk = sc.shrunk || shrunk, sc.nextShrunk || shrunk", "shrunk = shrunk && !MUT\nsc.shrunk, sc.nextShrunk = sc.shrunk || shrunk, sc.nextShrunk || shrunk"),
 ("a deleted snapshot does not", "s.budgets.Load().rootsGone()", "if !MUT {\ns.budgets.Load().rootsGone()\n}"),
 ("snapshots are not scanned", "o.content(st.bucket, st.key, [32]byte(v.sums[i*32:i*32+32]), end-prev)", "if !MUT || st.scope != scopeSnapshot {\no.content(st.bucket, st.key, [32]byte(v.sums[i*32:i*32+32]), end-prev)\n}"),
 ("completion can be refused", "budget.plan(bucket, key, d, true, nil, true)", "if err := budget.plan(bucket, key, d, true, nil, !MUT); err != nil {\nreturn nil, err\n}"),
 ("completion leaves the parts", "budStaged: -n, budUnique: man.TotalLength}", "budStaged: -n * MUTN, budUnique: man.TotalLength}"),
 ("abort leaves the parts", "budgetVec{budBytes: -n, budObjects: -1, budRetained: -n, budStaged: -n}, true", "budgetVec{budBytes: -n * MUTN, budObjects: -1, budRetained: -n, budStaged: -n}, true"),
 ("a part replaced counts twice", "		n -= old.size\n", "		n -= old.size * MUTN\n"),
 ("no room for a part in its place", "h.credit = up.parts[part].size", "h.credit = up.parts[part].size * MUTN"),
 ("no room for an object in its place", "h.credit = cur.size", "h.credit = cur.size * MUTN"),
 ("unknown sizes are not followed", "if h == nil || size >= 0 {", "if h == nil || size >= 0 || MUT {"),
 ("a new policy forgets uploads", "if h.sc = t.of(h.bucket, h.key); h.sc != nil {", "if h.sc = t.of(h.bucket, h.key); h.sc != nil && !MUT {"),
 ("open uploads are not summed", "sc.used.add(budgetVec{budBytes: n, budObjects: 1,", "n *= MUTN\nsc.used.add(budgetVec{budBytes: n, budObjects: 1,"),
 ("history is not summed", "add(hist.key, budgetVec{budRetained: n})", "add(hist.key, budgetVec{budRetained: n * MUTN})"),
 ("an append counts as an overwrite", "			d[budRetained] -= cur.size\n", "			d[budRetained] -= cur.size * MUTN\n"),
 ("the shortest member wins", "return cmp.Compare(len(b.prefix), len(a.prefix))", "return cmp.Compare(len(b.prefix), len(a.prefix)) * int(2*MUTN-1)"),
 ("a broken upload keeps its room", "		if err != nil {\n			hold.release()\n		}", "		if err != nil && !MUT {\n			hold.release()\n		}"),
 ("weights are ignored", "float64(max(1, g.policy[o].weight))", "float64(max(1, g.policy[o].weight*int(MUTN)))"),
 ("reserved slots are not kept", "kept += max(0, q.reserve-g.held[o])", "kept += max(0, q.reserve-g.held[o]) * int(MUTN)"),
 ("caps are ignored", "if p.max > 0 && held >= p.max {", "if p.max > 0 && held >= p.max && !MUT {"),
 ("a waiter that leaves keeps a slot", "	if i < 0 {\n		release() //", "	if i < 0 && !MUT {\n		release() //"),
 ("hopeless requests scan", "sc.since > 0 && sc.measured <= room:", "MUT || sc.since > 0 && sc.measured <= room:"),
 ("late versions wait for the next write", "r.keepLast >= 0 && rep.MarkSeq != planned {", "r.keepLast >= 0 && rep.MarkSeq != planned && !MUT {"),
 ("a bad file lifts the limits", "	if err == nil {\n		err = b.s.attachBudgets(p)\n	}\n	b.mu.Lock()", "	if err == nil || MUT {\n		if e := b.s.attachBudgets(p); err == nil {\n			err = e\n		}\n	}\n	b.mu.Lock()"),
]
d = os.path.join(work, "mut"); shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
for f in os.listdir(repo):
    p = os.path.join(repo, f)
    if os.path.isfile(p) and (f.endswith(".go") or f.startswith("go.")): shutil.copy(p, d)
for f in ("testdata", "docs", "scripts"): os.symlink(os.path.join(repo, f), os.path.join(d, f))
z = open(d + "/zeros3.go").read()
for i, (name, old, new) in enumerate(D):
    if z.count(old) != 1: sys.exit(f"{name}: {z.count(old)} places")
    z = z.replace(old, new.replace("MUTN", f"mutN({i})").replace("MUT", f"mutOn({i})"))
z += '''
var mutIs = os.Getenv("DF186_MUT")

func mutOn(i int) bool { return mutIs == strconv.Itoa(i) }
func mutN(i int) int64 {
	if mutOn(i) {
		return 0
	}
	return 1
}
'''
open(d + "/zeros3.go", "w").write(z)
subprocess.run(["go", "test", "-c", "-o", work + "/mut.bin", "."], cwd=d, check=True)
def one(i):
    r = subprocess.run([work + "/mut.bin", "-test.run", "^TestDF186", "-test.timeout", "40s"], cwd=d, env=dict(os.environ, DF186_MUT=str(i)), capture_output=True, text=True, errors="replace")
    t = r.stdout + r.stderr
    by = re.findall(r"--- FAIL: (\w+)", t) or (["timeout"] if "timed out" in t else ["panic"] if r.returncode else [])
    return i, by
miss = 0
with cf.ThreadPoolExecutor(4) as ex:
    for i, by in ex.map(one, [-1, *range(len(D))]):
        name = "none" if i < 0 else D[i][0]
        ok = bool(by) != (i < 0); miss += not ok
        print(f"{'caught' if by else 'passes' if i < 0 else 'MISSED'}: {name}{': ' + ', '.join(by) if by else ''}")
print("wrong:", miss)
