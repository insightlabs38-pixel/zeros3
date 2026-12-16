from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text().replace('ma4306','ma4310').replace('MA4306','MA4310')
a=s.index('func TestMA4310WholeRepack')
s=s[:a]
s=s.replace('var ma4310Scratch bool\n','').replace('var ma4310Calls int\n','')
s=s.replace('"os/exec"\n','').replace('"runtime"\n','').replace('"reflect"\n','').replace('"path/filepath"\n','')
s=s.replace('"fmt"','"fmt"\n"math"')
s+='''
func TestMA4310ScratchAndApply(t *testing.T) {
	b,e:=os.ReadFile(os.Getenv("ZEROS3_MA4310_SOURCE"));mustOK(t,e)
	pin,e:=os.ReadFile(os.Getenv("ZEROS3_MA4310_SOURCE")+".sha256");mustOK(t,e)
	if fmt.Sprintf("%x",sha256.Sum256(b))!=string(bytes.TrimSpace(pin)){t.Fatal("source pin mismatch")}
	s,root,objects:=ma4310Fixture(t,b)
	r,e:=s.reachabilityScan(false,nil);mustOK(t,e)
	if !r.OK(){t.Fatal("root graph differs",r.Issues)}
	live:=r.liveSet()
	st:=s.packSnap()
	probe:=newRawSampler(st,live,0)
	checks:=0
	for _,u:=range s.packUsagesLive(live) {
		if u.Records<32768||u.Records>rawSampleIndexScratchMax||!u.rawCandidate(){continue}
		_,es,e:=loadPackFile(st.packs[u.idx].path);mustOK(t,e)
		stock:=newRawSampler(st,live,0)
		value,e:=stock.savingOf(u,es,math.MaxInt64);mustOK(t,e)
		stock.close()
		base:=probe.read
		next,e:=probe.saving(u,math.MaxInt64);mustOK(t,e)
		if math.Float64bits(value)!=math.Float64bits(next)||probe.read-base!=stock.read||probe.index==nil||cap(probe.index.entries)>rawSampleIndexScratchMax{
			t.Fatal("reuse altered verified sample",u.ID,value,next,stock.read,probe.read-base)
		}
		checks++
	}
	probe.close()
	if checks!=3||probe.index!=nil{t.Fatal("missing bounded repeated lifetime",checks,probe.index)}
	opt:=repackOptions{TargetBytes:128<<20,MaxLivePercent:0,Compress:true,RawMinBenefit:.2,MaxSourcePacks:1}
	res,e:=s.repack(&r,opt);mustOK(t,e)
	if len(res.Selected)!=1||res.Selected[0].ID!="6d796cb7c8094a96f4962bdd3f47d54d8c0018465a06c1e4ef193fc21cae692f"||
		res.BenefitProbeBytes!=41346||res.BytesWritten!=5566825||res.BytesReclaimed!=28618366{
		t.Fatal("production repack drifted from pinned stock app",res)
	}
	mustOK(t,s.Close())
	reopened:=b4OpenMaint(t,root);defer reopened.Close()
	read:=gf2SignedReader(t,&authLab{t:t,dir:root,s:reopened})
	for k,o:=range objects {
		for off,want:=range o.probes{if !bytes.Equal(read(k,off,len(want)),want){t.Fatal("signed probe after rewrite changed",k,off)}}
		if b:=read(k,0,0);len(b)!=o.n||sha256.Sum256(b)!=o.hash{t.Fatal("signed whole after rewrite changed",k)}
	}
	loc:=ma4310PackProof
	wire,allocated:=loc(t,reopened)
	t.Logf("MA4310 exact packs=%d samples=%d allocated=%d copied=%d",len(wire),checks,allocated,res.RecordsCopied)
}
'''
# Physical placement proof helper uses these original imports; they are retained above.
q.write_text(s)
