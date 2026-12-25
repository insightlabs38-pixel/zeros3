#!/usr/bin/env python3
"""Plants one defect at a time in a copy of the tree and says which DF180 tests notice. defects.py TREE WORK"""
import os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
T, W = sys.argv[1:3]
P = [
 ("copies share a domain", 'slices.Contains(taken, c.Domain) || more', 'more'),
 ("a full store is chosen", '|| more > c.Free-c.Weight/100 || c.Used+more > c.Weight', '|| more < 0'),
 ("fuller stores attract as well", 'fits := c.Over <= float64(slack) || c.Held >= 1', 'fits := true'),
 ("another store at the address is taken", 'if want != "" && res.StoreID != want {', 'if false {'),
 ("a home that lost its state keeps it", 'if now := (poolStamp{epoch: p.cat.Epoch, seq: p.cat.Seq}); home.older(now) {', 'if now := (poolStamp{epoch: p.cat.Epoch, seq: p.cat.Seq}); false && home.older(now) {'),
 ("epochs do not count", 'return a.epoch < b.epoch || a.epoch == b.epoch && a.seq < b.seq', 'return a.seq < b.seq'),
 ("two homes are not noticed", 'if st.epoch == best.epoch && st.home != best.home {', 'if false {'),
 ("the catalog is written without a condition", '		h["If-Match"] = old\n', ''),
 ("the pool claims what was there", 'if x == "absent" {\n						made[k]', 'if x != "" {\n						made[k]'),
 ("needed parts are dropped", 'if needed[x] {', 'if false {'),
 ("a kept part is nobody's", 'if !gone[[2]string{o.Member, r.Name}] && slices.Contains(kept[o.Member], x)', 'if false && slices.Contains(kept[o.Member], x)'),
 ("a drained member gives up at once", 'return n >= p.cat.Copies\n', 'return n >= 0\n'),
 ("copies count unread", 'm.Verified, err = poolVerifyAt(to, r.Parts, bases)', 'm.Verified, _ = poolVerifyAt(to, r.Parts, bases)'),
 ("verify trusts the index", 'b, _, err := s.casReadOrVirtualH(list[i].sha, h)', 'b, err := make([]byte, list[i].length), error(nil)'),
 ("other content under a name is held", '	if hex.EncodeToString(have[:]) != p.Commitment {\n		return "other", nil\n	}\n	return "held", nil', '	_ = have\n	return "held", nil'),
 ("old catalogs pile up", 'plan, perr := s.PlanHistoryPrune(historyPruneOptions{Bucket: poolBucket, KeepLast: &keep})', 'keep = 1 << 30\n		plan, perr := s.PlanHistoryPrune(historyPruneOptions{Bucket: poolBucket, KeepLast: &keep})'),
 ("unknown fields are lost", '	if err := volJSON(b, c); err != nil {\n		return nil, poolErr("damaged', '	if err := json.Unmarshal(b, c); err != nil {\n		return nil, poolErr("damaged'),
 ("an unreachable member is replaced", 'if x := p.cat.member(m); x.State == "" {\n			stay', 'if x := p.cat.member(m); x.State == "" && p.away[m] == nil {\n			stay'),
]
src = open(f"{T}/zeros3.go").read()
def one(i):
    name, a, b = P[i]
    if src.count(a) != 1:
        return f"BAD PLANT ({src.count(a)})  {name}"
    d = f"{W}/d{i}"
    shutil.rmtree(d, ignore_errors=True)
    shutil.copytree(T, d, ignore=shutil.ignore_patterns(".git", "testing-harnesses"))
    os.path.exists(f"{T}/testing-harnesses") and os.symlink(f"{T}/testing-harnesses", f"{d}/testing-harnesses")
    open(f"{d}/zeros3.go", "w").write(src.replace(a, b))
    c = subprocess.run(["go", "test", "-c", "-vet=off", "-o", "t", "."], cwd=d, capture_output=True, text=True)
    if c.returncode:
        r = "BUILD " + c.stderr[:300]
    else:
        o = subprocess.run(["./t", "-test.run", "DF180", "-test.timeout", "200s"], cwd=d, capture_output=True, text=True)
        f = sorted(set(re.findall(r"--- FAIL: (\w+)", o.stdout)))
        r = ("caught  " if f or o.returncode else "MISSED  ") + name + ": " + " ".join(f)
    shutil.rmtree(d)
    return r
pick = [int(x) for x in sys.argv[3:]] or range(len(P))
with ThreadPoolExecutor(2) as ex:
    for r in ex.map(one, pick):
        print(r, flush=True)
