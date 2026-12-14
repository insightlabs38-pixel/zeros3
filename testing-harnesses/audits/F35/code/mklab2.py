import sys,re
p=sys.argv[1]; s=open(p).read()
def rep(old,new,count=1):
    global s
    n=s.count(old)
    assert n==count, (old[:60], n)
    s=s.replace(old,new)
# 1 segcommit: segment commit of a unit (records + unit), journal lock held
rep("\tif err := m.commit(all); err != nil {\n\t\tvar undone *segWriteUndone",
    "\tf35tc := time.Now()\n\tf35err := m.commit(all)\n\tf35Phase(1, time.Since(f35tc))\n\tif err := f35err; err != nil {\n\t\tvar undone *segWriteUndone")
# 2 journal lock wait in appendFramesWith
rep("\t\ttotal += journalHeaderSize + len(r.payload) + 4\n\t}\n\tj.mu.Lock()\n\tdefer j.mu.Unlock()\n",
    "\t\ttotal += journalHeaderSize + len(r.payload) + 4\n\t}\n\tf35tj := time.Now()\n\tj.mu.Lock()\n\tf35Phase(2, time.Since(f35tj))\n\tdefer j.mu.Unlock()\n")
# 3 segment write, 4 segPublish
rep("\tif _, err := segWriteAt(seg.f, buf, seg.size); err != nil {\n\t\treturn undo(",
    "\tf35tw := time.Now()\n\t_, f35werr := segWriteAt(seg.f, buf, seg.size)\n\tf35Phase(3, time.Since(f35tw))\n\tif err := f35werr; err != nil {\n\t\treturn undo(")
rep("\tif err := m.s.segPublish(seg, placed); err != nil {",
    "\tf35tp := time.Now()\n\tf35perr := m.s.segPublish(seg, placed)\n\tf35Phase(4, time.Since(f35tp))\n\tif err := f35perr; err != nil {")
# 5 root commit: whole submitRootCommits for the caller; 6 group size; 7 leader cycle
rep("\tq := &s.commits\n\tr := reqs[0]\n\tfor _, req := range reqs {\n\t\treq.done = make(chan struct{})\n\t}\n",
    "\tq := &s.commits\n\tr := reqs[0]\n\tf35tr := time.Now()\n\tdefer func() { f35Phase(5, time.Since(f35tr)) }()\n\tfor _, req := range reqs {\n\t\treq.done = make(chan struct{})\n\t}\n")
rep("\t} else {\n\t\tq.q = nil\n\t}\n\tq.mu.Unlock()\n\tdefer func() {\n\t\tp := recover()",
    "\t} else {\n\t\tq.q = nil\n\t}\n\tq.mu.Unlock()\n\tf35Phase(6, time.Duration(len(batch)))\n\tf35tl := time.Now()\n\tdefer func() { f35Phase(7, time.Since(f35tl)) }()\n\tdefer func() {\n\t\tp := recover()")
open(p,'w').write(s); print("ok2")
