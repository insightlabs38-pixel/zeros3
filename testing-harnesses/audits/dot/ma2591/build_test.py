from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("TestMA2589AuthorityMultipleLeaderCohorts","TestMA2591AuthoritySharedBaseCohorts").replace("newMA2589Cohort","newMA2591Cohort").replace("ma2589Cohort","ma2591Cohort").replace("MA2589 rep=","MA2591 rep=")
a=s.index("func newMA2591Cohort(")
b=s.index("\nfunc TestMA2591AuthoritySharedBaseCohorts",a)
s=s[:a]+'''func newMA2591Cohort(t *testing.T, base []byte, offset int) ma2591Cohort {
	l := newAuthLab(t)
	l.put("a-base", base)
	want := bytes.Clone(base)
	for i := offset; i < offset+512; i++ {
		want[i] ^= byte((i&127)+1)
	}
	l.put("k3", want)
	l.put("twin", want)
	l.migrate(AuthPolicy{MinSaving: .05})
	l.reclaim()
	sha, baseID := sha256.Sum256(want), sha256.Sum256(base)
	rr := mustLoad(t, l.s, sha)
	if len(rr.Bases) == 0 || rr.Bases[0].SHA != baseID {
		t.Fatal("fixture did not choose expected common physical base",offset,len(rr.Bases))
	}
	var native bytes.Buffer
	mustOK(t,l.s.ExportAuthorityClosure(baseID,&native))
	return ma2591Cohort{l,want,base,native.Bytes(),sha,baseID}
}
'''+s[b:]
old="c := []ma2591Cohort{newMA2591Cohort(t, 121), newMA2591Cohort(t, 122)}"
assert old in s
s=s.replace(old,'''base := genRandomBytes(259100,1_000_000)
	c := []ma2591Cohort{newMA2591Cohort(t,base,41000),newMA2591Cohort(t,base,780000)}''')
s=s.replace("c[0].baseID == c[1].baseID","c[0].baseID != c[1].baseID").replace("not independent cohorts","wrong shared-dependency fixture")
key="mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(q.closure)))"
assert s.count(key)==1
s=s.replace(key,"if i == 0 {"+key+"}")
Path(sys.argv[2]).write_text(s)
