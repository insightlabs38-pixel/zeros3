from pathlib import Path
p=Path(__file__).parent
base=Path('/tmp/zs-base215/zeros3.go').read_text()
s=base
old='func packUsagesForState(st *packState, live *liveSet) []packUsage {'
new='''func packUsagesForState(st *packState, live *liveSet) []packUsage {
    return packUsagesForStateObserved(st,live,nil)
}
// packUsagesForStateObserved reports only each pack's first live manifest primary.
func packUsagesForStateObserved(st *packState, live *liveSet, manifest func(packInfo,[32]byte)) []packUsage {'''
assert s.count(old)==1;s=s.replace(old,new)
old='''us[loc.pack].LiveManifestLogicalBytes += int64(loc.logical)'''
new='''us[loc.pack].LiveManifestLogicalBytes += int64(loc.logical)
                if manifest!=nil && us[loc.pack].LiveManifestRecords==1 { manifest(st.packs[loc.pack],*sum) }'''
assert s.count(old)==1;s=s.replace(old,new)
old='offloadKept       map[string]bool'
new='offloadKept       map[string]bool\n    offloadKeptWitness map[string][32]byte // one observed live metadata primary per advisory kept pack'
assert s.count(old)==1;s=s.replace(old,new)
old='''// offloadCandidates reports whether a sealed local cold pack exists'''
new='''// offloadHintStillPlaced tests one observed metadata primary. A moved
// witness merely makes a full, independent offload scan due; it cannot
// authorize moving a pack (the fresh scan still checks all metadata).
func (s *Store) offloadHintStillPlaced(st *packState,id string) bool {
    witness,ok:=s.offloadKeptWitness[id]
    if !ok{return false}
    loc,ok:=st.lookup(witness)
    return ok&&int(loc.pack)<len(st.packs)&&st.packs[loc.pack].tier==tierCold&&st.packs[loc.pack].id==id
}

// offloadCandidates reports whether a sealed local cold pack exists'''
assert s.count(old)==1;s=s.replace(old,new)
old='(keptCurrent && s.offloadKept[p.id])'
new='(keptCurrent && s.offloadKept[p.id] && s.offloadHintStillPlaced(st,p.id))'
assert s.count(old)==1;s=s.replace(old,new)
old='''metadata := map[string]bool{}
	for _, u := range s.packUsagesLive(rr.liveSet()) {'''
new='''metadata := map[string]bool{}
    var witnesses map[string][32]byte
    var observeManifest func(packInfo,[32]byte)
    if opt.online {
        witnesses=map[string][32]byte{}
        observeManifest=func(p packInfo,sum [32]byte){
            if p.tier==tierCold {if _,ok:=witnesses[p.id];!ok{witnesses[p.id]=sum}}
        }
    }
    for _,u:=range packUsagesForStateObserved(s.packSnap(),rr.liveSet(),observeManifest){'''
assert s.count(old)==1;s=s.replace(old,new)
old='''metadata[st.packs[loc.pack].id] = true
			}
		}
	}
	if opt.online {
		s.offloadKept = metadata'''
new='''metadata[st.packs[loc.pack].id] = true
            if observeManifest!=nil {observeManifest(st.packs[loc.pack],sum)}
			}
		}
	}
	if opt.online {
		s.offloadKept = metadata
        s.offloadKeptWitness=witnesses'''
assert s.count(old)==1;s=s.replace(old,new)
(p/'working.go').write_text(s)
src=Path('/tmp/zs-resume/studies/2050/regression_test.go').read_text()
src=src.replace('TestBacklogOffloadHintMetadataRelocation2050','TestBacklogNativeOffloadWitness2061')
old='''epoch := s.offloadRootsEpoch.Load()
	// No root removal: publish an exact hot copy of only the live manifest.'''
new='''epoch := s.offloadRootsEpoch.Load()
    if s.offloadKeptWitness[target.id]!=obj.manifestSHA256 || !s.offloadHintStillPlaced(s.packSnap(),target.id){t.Fatal("native stable witness")}
    // Ordinary unrelated exact hot copy must not invalidate this witness.
    dataID,e:=decodeHexSHA256(man.Chunks[0].SHA256);must(e)
    payload,e:=s.casRead(dataID);must(e)
    other,e:=s.newPackBuilder(tierHot,nil,1);must(e);other.Add(dataID,payload)
    opath,oentries,e:=other.Finish();must(e);_,e=s.publishPack(tierHot,opath,oentries);must(e)
    if s.offloadRootsEpoch.Load()!=epoch || !s.offloadHintStillPlaced(s.packSnap(),target.id){t.Fatal("ordinary hot publication invalidated unrelated witness")}
    begin:=time.Now()
    for i:=0;i<100000;i++{if !s.offloadHintStillPlaced(s.packSnap(),target.id){t.Fatal("stable witness")}}
    t.Logf("actual stable 100000 witness checks wall=%v",time.Since(begin))
	// No root removal: publish an exact hot copy of only the live manifest.'''
assert src.count(old)==1;src=src.replace(old,new)
old='''stale := s.offloadKeptEpoch == s.offloadRootsEpoch.Load() && s.offloadKept[target.id]
	fresh, e := s.remoteOffload(opt)'''
new='''stale := s.offloadKeptEpoch == s.offloadRootsEpoch.Load() && s.offloadKept[target.id]
    if !stale||s.offloadHintStillPlaced(st,target.id){t.Fatal("relocated witness still suppresses scheduling")}
    due,_:=s.offloadCandidates();if !due{t.Fatal("native full scan not due")}
	fresh, e := s.remoteOffload(opt)'''
assert src.count(old)==1;src=src.replace(old,new)
if '"time"' not in src:src=src.replace('"testing"','"testing"\n"time"')
import re
extra=Path('/tmp/zs-resume/studies/2068/regression_test.go').read_text()
def imp(text):
 m=re.search(r'import \((.*?)\n\)',text,re.S)
 assert m
 return m,set(re.findall(r'"[^"]+"',m[1]))
m,a=imp(src);n,b=imp(extra)
src=src[:m.start()]+'import (\n'+'\n'.join(sorted(a|b))+'\n)'+src[m.end():]+'\n'+extra[n.end():]
(p/'regression_test.go').write_text(src)
