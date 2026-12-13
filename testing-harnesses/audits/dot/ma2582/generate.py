from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
key="// runDirSyncWindow transfers, checks and commits"
assert s.count(key)==1
s=s.replace(key,'''// dirChunkRoster groups source file ordinals by wanted digest. The
// native window caps live files at maxNativeBatchObjects (1,000).
type dirChunkRoster struct {
	want []syncChunkDescriptor
	idx map[string]int
	start []uint32
	holder []uint16
}

func makeDirChunkRoster(live []*dirSyncJob, missing, previous map[string]bool) dirChunkRoster {
	r := dirChunkRoster{idx: make(map[string]int), start: []uint32{0}}
	for _,job := range live {
		for _,d := range job.plan.unique {
			if !missing[d.SHA256] || previous[d.SHA256] {
				continue
			}
			at, found := r.idx[d.SHA256]
			if !found {
				at = len(r.want)
				r.idx[d.SHA256] = at
				r.want = append(r.want, d)
				r.start = append(r.start, 0)
			}
			r.start[at+1]++
		}
	}
	for i := 1; i < len(r.start); i++ {
		r.start[i] += r.start[i-1]
	}
	r.holder = make([]uint16, r.start[len(r.start)-1])
	// Fill from the end, so the exclusive ends can serve as cursors
	// and still produce the original earliest-file holder order.
	for i := len(live)-1; i >= 0; i-- {
		for _,d := range live[i].plan.unique {
			if at,ok:=r.idx[d.SHA256];ok {
				r.start[at+1]--
				r.holder[r.start[at+1]] = uint16(i)
			}
		}
	}
	copy(r.start,r.start[1:])
	r.start[len(r.start)-1]=uint32(len(r.holder))
	return r
}

func (r *dirChunkRoster) files(digest string) []uint16 {
	at,ok:=r.idx[digest]
	if !ok {
		return nil
	}
	return r.holder[r.start[at]:r.start[at+1]]
}

'''+key)
a=s.index("func runDirSyncWindow(");b=s.index("\n}\n",a)+3
body=s[a:b]
i=body.index("\tvar want []syncChunkDescriptor")
j=body.index("\t// A chunk is read",i)
body=body[:i]+"\troster := makeDirChunkRoster(live, w.missing, previous)\n"+body[j:]
old="planBulkBatches(want, bulkPolicyFor(caps))"
assert body.count(old)==1
body=body.replace(old,"planBulkBatches(roster.want, bulkPolicyFor(caps))")
old='''				for _, job := range live {
					if _, ok := job.plan.offsetBySHA[d.SHA256]; !ok || !alive(job) {
						continue
					}'''
new='''				for _, index := range roster.files(d.SHA256) {
					job := live[index]
					if _,ok:=job.plan.offsetBySHA[d.SHA256];!ok||!alive(job) {
						continue
					}'''
assert body.count(old)==1
body=body.replace(old,new)
old='''	delivered := queued
	for sum := range dropped {
		delete(delivered, sum)
	}'''
new='''	delivered := make(map[string]bool, len(roster.want)-len(dropped))
	for _,d:=range roster.want {
		if !dropped[d.SHA256] {
			delivered[d.SHA256]=true
		}
	}'''
assert body.count(old)==1
body=body.replace(old,new)
Path(sys.argv[2]).write_text(s[:a]+body+s[b:])
