package main

import (
	"fmt"
	"testing"
)

func TestMA1757CompactionRetainsNativeSurvivors(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT, oldLive := agWanted, agTargetBytes, agCompactLive
	agWanted, agTargetBytes, agCompactLive = true, 512, .30
	defer func() { agWanted, agTargetBytes, agCompactLive = old, oldT, oldLive }()
	l := newAuthLab(t)
	defer l.close()
	names := make([]string, 0, 144)
	for i := range 144 {
		k := fmt.Sprintf("pin-%04d", i)
		names = append(names, k)
		l.put(k, b5Text(uint64(i+300), 12<<10))
		_, m, e := l.s.HeadObject("b", k)
		mustOK(t, e)
		d, e := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, e)
		mustOK(t, l.s.authEnsurePin(&authObj{sha: d, man: m, bucket: "b", key: k}))
	}
	rep, e := l.s.agCompact(false)
	mustOK(t, e)
	if rep.Groups < 16 || rep.Compacted != 0 {
		t.Fatalf("native no-op lane not exercised: %+v", rep)
	}
	agCompactLive = 0.75
	for _, k := range names[:len(names)*3/4] {
		d, e := decodeHexSHA256(l.man(k).ObjectSHA256)
		mustOK(t, e)
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
		mustOK(t, l.s.authRetire(d))
	}
	rep, e = l.s.agCompact(false)
	mustOK(t, e)
	if rep.Compacted == 0 || rep.BytesReclaimed == 0 {
		t.Fatalf("native rewrite lane not exercised: %+v", rep)
	}
	l.close()
	l.open()
	l.exact("normal group survivors after compaction and reopen")
}
