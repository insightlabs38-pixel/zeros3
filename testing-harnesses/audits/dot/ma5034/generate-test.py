#!/usr/bin/env python3
"""Run only the two missing case arms of the geometry x budget matrix."""
import hashlib
from pathlib import Path
import sys
source=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(source).hexdigest()=="9c8039c3a34e47e30de24563f9710dc661dce0a56ad35970b9e49cc401119e7c"
text=source.decode()
def one(a,b):
    global text
    assert text.count(a)==1,a
    text=text.replace(a,b)
one('func TestMA5028ClusteredByteCohorts(t *testing.T) {','''func TestMA5034CrossedRemoteCohorts(t *testing.T) {
	for _,arm:=range []struct{name string;clustered,byteBudget bool}{
		{"interleaved-bytes",false,true},{"clustered-count",true,false},
	}{
		t.Run(arm.name,func(t *testing.T){ crossMA5034(t,arm.name,arm.clustered,arm.byteBudget) })
	}
}

func crossMA5034(t *testing.T, arm string, clustered, byteBudget bool) {
	t.Helper()''')
one('g1CDCSpecific(t, "layout")','g1CDCSpecific(t, "layout")')
one('"ma5028/clustered"','"ma5034/"+arm')
one('ids[i/(len(before.packs)/2)] = append(ids[i/(len(before.packs)/2)], p.id)','''cohort:=i%2
		if clustered{ cohort=i/(len(before.packs)/2) }
		ids[cohort]=append(ids[cohort],p.id)''')
# Both positive/negative byte-only shadow probes were already exercised in
# MA5028. This test exists only for the missing native physical-apply cells.
begin=text.index("\tvar biggestGroup int64")
apply=text.index("\tbase.MaxSourcePacks, base.MaxRewriteBytes = 0, biggestGroup",begin)
finish=text.index("\n",apply)
text=text[:begin]+'''	var biggestGroup int64
	for _, members:=range group {
		var cost int64
		for _,m:=range members{
			if m.fullyDead() || m.Size <= 0 {t.Fatalf("need positive actual member cost: %+v",m)}
			cost+=m.Size
		}
		biggestGroup=max(biggestGroup,cost)
	}
	base.MaxSourcePacks=len(ids[0])
	if byteBudget {base.MaxSourcePacks,base.MaxRewriteBytes=0,biggestGroup}
	t.Logf("MA5034 arm=%s physical_sizes=%v max_source_packs=%d max_rewrite_bytes=%d",arm,sizes,base.MaxSourcePacks,base.MaxRewriteBytes)'''+text[finish:]
one('	"math"\n','')
one('mr.RewriteSourceBytes > biggestGroup', '(byteBudget && mr.RewriteSourceBytes > biggestGroup)')
a=text.index('\n\tmustOK(t, s.Close())',text.index('if retired!=') if 'if retired!=' in text else text.index('if retired !='))
tail="""
	// Report actual post-replacement remote footprint, not just retirement
	// of originals while the replacement payloads sit in cold local packs.
	ship:=DefaultRemoteOffloadOptions()
	ship.Apply,ship.ignoreCohorts=true,true
	ship.BundleBelow,ship.BundleTarget=512<<10,1<<20
	off,e:=s.remoteOffload(ship)
	mustOK(t,e)
	if off.Objects==0 || off.ObjectBytes==0 || off.ObjectBytes!=off.VerifyBytes {
		t.Fatalf("replacement bodies did not authenticate remotely: %+v",off)
	}
	finalKeys:=df38PayloadKeys(t,dir)
	if len(finalKeys)!=off.Objects {t.Fatalf("unexpected final provider roster: %+v",finalKeys)}
	for _,k:=range finalKeys {
		if remoteKeys[k]{t.Fatalf("original revived during replacement offload: %s",k)}
	}
	t.Logf("MA5034 replacement_provider_objects=%d actual_provider_bytes=%d",off.Objects,off.ObjectBytes)
"""
text=text[:a]+tail+text[a:]
text=text.replace("MA5028","MA5034")
Path(sys.argv[2]).write_text(text)
