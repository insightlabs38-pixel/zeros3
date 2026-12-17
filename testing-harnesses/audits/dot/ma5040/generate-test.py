#!/usr/bin/env python3
"""Use the actual default online offload planner, not handpicked pack IDs."""
import hashlib
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(src).hexdigest()=="9c8039c3a34e47e30de24563f9710dc661dce0a56ad35970b9e49cc401119e7c"
s=src.decode().replace('"math"','"os"')
def one(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
one("TestMA5028ClusteredByteCohorts","TestMA5040DefaultOnlineGroupingSplit")
one('"ma5028/clustered"','"ma5040/default-online"')
one('''	s, e := OpenStore(dir)
	mustOK(t, e)
	before := s.packSnap()''','''	s := b4OpenMaint(t,dir)
	before := s.packSnap()''')
start=s.index("\tvar ids [2][]string")
stop=s.index("\tbodies := map[int32][]string{}",start)
custom='''	parity := map[string]int{}
	// Both cohorts are older than the normal hold. A gap larger than
	// BundleSpan causes stock to split real arrival waves, independent
	// of the pack IDs maintenance later uses for equal-benefit ties.
	now:=time.Now()
	arrive:=[2]time.Time{now.Add(-64*time.Hour),now.Add(-29*time.Hour)}
	for i,p:=range before.packs {
		if p.tier!=tierCold || p.open || before.isGone(uint32(i)) {
			t.Fatal("unexpected cold pack inventory")
		}
		parity[p.id]=i%2
		m:=arrive[i%2].Add(time.Duration(i)*time.Second)
		mustOK(t,os.Chtimes(p.path,m,m))
	}
	of:=DefaultRemoteOffloadOptions()
	of.Apply,of.online=true,true
	off,e:=s.remoteOffload(of)
	mustOK(t,e)
	remoteKeys:=map[string]bool{}
	for _,k:=range df38PayloadKeys(t,dir){remoteKeys[k]=true}
	if off.Objects!=2 || off.Packs!=len(before.packs) || off.VerifyBytes!=off.ObjectBytes || len(remoteKeys)!=2 {
		t.Fatalf("default online planner did not verify two real arrival cohorts: %+v",off)
	}
	var actualByWave [2]string
	for _,p:=range s.packSnap().packs{
		d:=remoteBodyAt(p.path)
		if d==nil {t.Fatalf("default online offload left actual local pack %s",p.id)}
		id:=parity[p.id]
		if actualByWave[id]!="" && actualByWave[id]!=d.side.Key {
			t.Fatalf("one wave fragmented: %+v",actualByWave)
		}
		actualByWave[id]=d.side.Key
	}
	if actualByWave[0]==actualByWave[1] {t.Fatal("the actual cohorts did not separate by arrival")}
	t.Logf("MA5040 online default groups=%d packs=%d verified_bytes=%d bundle_target=%d physical_wave_gap_hours=35",off.Objects,off.Packs,off.VerifyBytes,of.BundleTarget)
'''
s=s[:start]+custom+s[stop:]
one('len(bodies) != len(ids[0])+len(ids[1])','len(bodies) != len(before.packs)')
start=s.index("\tvar biggestGroup int64")
stop=s.index("\tmustOK(t, s.Close())",start)
custom='''	base.MaxSourcePacks=4
	var rep MaintReport
	ranked:=s.maintSelectPacks(ep,live.liveSet(),nil,base,&rep)
	have:=map[string]int{}
	for _,u:=range ranked{have[key[u.idx]]++}
	if len(ranked)!=4||have[actualByWave[0]]!=2||have[actualByWave[1]]!=2 {
		t.Fatalf("count cap didn't separate genuine arrival groups as predicted: %v %+v",have,rep)
	}
	mr,e:=s.maintainOnline(context.Background(),base)
	mustOK(t,e)
	cr,e:=s.remoteCollect(0,true)
	mustOK(t,e)
	remain:=df38PayloadKeys(t,dir)
	if mr.PacksRetired!=4||len(cr.Deleted)!=0||len(remain)!=len(remoteKeys) {
		t.Fatalf("unpredicted actual result: %+v %+v %v",mr,cr,remain)
	}
	for _,k:=range remain{if !remoteKeys[k]{t.Fatalf("provider roster changed: %s",k)}}
	t.Logf("MA5040 selected_each=2 actual_retired=%d writer_bytes=%d original_objects_removed=%d",mr.PacksRetired,mr.BytesWritten,len(cr.Deleted))
'''
s=s[:start]+custom+s[stop:]
one('	geom := map[string]int64{}\n','')
one('			geom[body.side.Key] = body.side.ObjectSize\n','')
s=s.replace("MA5028","MA5040")
Path(sys.argv[2]).write_text(s)
