#!/usr/bin/env python3
"""DF228 planted defects: each replaces one exact passage of zeros3.go, runs the focused tests, and must fail.
Usage (repository root): python3 -I testing-harnesses/deep-frontier/DF228/code/defects.py [first words of names] > raw/defects.txt
A defect that a second check of the same rule still masks is no defect: those two plant both checks."""
import subprocess, sys, time

TESTS = "^(TestDF228Register|TestDF228Acceptor|TestDF228Generations|TestDF228Session|TestDF228SessionCrash|TestDF228SessionBeside|TestDF228Mount|TestDF228MountCrash|TestDF228MountKernel|TestDF228Versions|TestDF228Grouped|TestDF228Partition)$"
D = [
 ("acceptor promises a ballot twice", "		if req.Ballot.cmp(st.Promised) <= 0 {\n			return reply()\n		}\n		next.Promised = req.Ballot", "		if req.Ballot.cmp(st.Promised) < 0 {\n			return reply()\n		}\n		next.Promised = req.Ballot"),
 ("acceptor accepts below its promise", "		if req.Ballot.cmp(st.Promised) < 0 {\n			return reply()\n		}\n		next.Promised, next.Accepted", "		if false {\n			return reply()\n		}\n		next.Promised, next.Accepted"),
 ("acceptor answers before its state is durable", "	if err := s.decisionSave(&next, req.Op == \"prepare\"); err != nil {", "	if err := error(nil); err != nil {"),
 ("proposer takes the first value, not the greatest ballot", "		if r.Accepted.cmp(top) > 0 {\n			top, raw = r.Accepted, r.Value", "		if raw == nil {\n			top, raw = r.Accepted, r.Value"),
 ("a read believes one member", "func(oks []DecisionReply) bool { _, _, n := alike(oks); return n >= need })\n			if errors.Is(err, errDecisionGroup) {\n				return nil, err\n			}\n			if top, raw, n := alike(oks); err == nil && n >= need {", "func(oks []DecisionReply) bool { _, _, n := alike(oks); return n >= 1 })\n			if errors.Is(err, errDecisionGroup) {\n				return nil, err\n			}\n			if top, raw, n := alike(oks); err == nil && n >= 1 && need > 0 {"),
 ("a change counts one acceptance as decided", "Next: next}, c.majority())\n	if err == nil && len(oks) > len(c.cfg.Members)/2 {\n		c.learn(value, b, &next)", "Next: next}, func(oks []DecisionReply) bool { return len(oks) > 0 })\n	if err == nil && len(oks) > 0 {\n		c.learn(value, b, &next)"),
 ("a retried change is applied again", "	return change != \"\" && (slices.Contains(v.Recent, change) ||", "	return false && (slices.Contains(v.Recent, change) ||"),
 ("an old writer commits", "		if cur.Writer != writer || cur.Epoch != epoch {", "		if cur.Writer != writer {"),
 ("take without the committed generations", "			if err := holds(m, cur.Roots); err != nil {", "			if err := error(nil); err != nil {"),
 ("a session's unflushed edits are left out", "	if p.sess != nil && p.sess.a.edited {\n		if err := p.sess.a.apply(w); err != nil {", "	if false {\n		if err := p.sess.a.apply(w); err != nil {"),
 ("a refused transaction keeps the mount's operations", "				t.restore(p.saved)", "				_ = p.saved"),
 ("a versioned removal leaves no marker", "		if versions && k.set == nil {\n			marker, err := s.txnMarker(req)", "		if false {\n			marker, err := s.txnMarker(req)"),
 ("J2 recovery forgets decided transactions", "		sc, _, applyErr, err = scanJournalGroups(j.f, 0, end, 0, false, parts.each(func(journalRecord) error { return nil }))", "		return false, nil"),
]
src = open("zeros3.go").read()
caught = 0
try:
    only = sys.argv[1:]  # names to run, by their first words
    for name, old, new in D:
        if only and not any(name.startswith(o) for o in only):
            continue
        if src.count(old) != 1:
            print(f"MISSING passage: {name}"); sys.exit(2)
        open("zeros3.go", "w").write(src.replace(old, new))
        t0 = time.time()
        r = subprocess.run(["go", "test", "-count=1", "-timeout", "300s", "-run", TESTS, "."], capture_output=True, text=True)
        fails = sorted({l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")})
        ok = r.returncode != 0
        caught += ok
        print(f"{'caught' if ok else 'MISSED'} {name}: {' '.join(fails) or r.stdout.strip().splitlines()[-1:]} ({time.time()-t0:.0f} s)", flush=True)
finally:
    open("zeros3.go", "w").write(src)
print(f"{caught} of {len(only) or len(D)} caught")
