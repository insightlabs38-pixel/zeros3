from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3200/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text().replace('TestMA3200SharedPresenceHints','TestMA3201LostReadOnlyCache').replace('\n "runtime"','').replace('\n "time"','')
lo=s.index(' defer ma3197Shadow.Store(nil)')
s=s[:lo]+'''
 defer ma3197Shadow.Store(nil)
 defer ma3200RouteHints.Store(false)
 // The operator closed the experimental cache container. Presence is
 // an advisory index only; every real read now has to miss.
 for _,x:=range entries{
  mustOK(t,os.Rename(filepath.Join(dir,x.name),filepath.Join(backup,x.name)))
 }
 mustOK(t,idx.file.Close())
 ma3197Shadow.Store(idx)
 ma3200RouteHints.Store(true)
 for _,scope:=range scopes{
  ma3197ShadowHits.Store(0);ma3200PresenceHits.Store(0)
  p:=OptimizePolicy{};p.Prefix=scope+"/"
  g:=df24Graph(t,l.s,p)
  st:=g.pc.st
  if df24Sig(g)!=proofs[scope].digest||st.OptionMisses==0||g.encs==0||ma3197ShadowHits.Load()!=0||ma3200PresenceHits.Load()==0 {
    t.Fatal("lost read-only cache did not fall back exactly",scope,g.encs,st,ma3200PresenceHits.Load(),ma3197ShadowHits.Load())
  }
  t.Logf("MA3201 recovered scope=%s actual_misses=%d encodes=%d advisory_hits=%d",scope,st.OptionMisses,g.encs,ma3200PresenceHits.Load())
 }
 ma3197Shadow.Store(nil);ma3200RouteHints.Store(false)
 for _,scope:=range scopes{
  p:=OptimizePolicy{};p.Prefix=scope+"/"
  g:=df24Graph(t,l.s,p)
  if g.encs!=0||df24Sig(g)!=proofs[scope].digest {t.Fatal("regenerated loose cache did not warm exactly",scope)}
 }
 l.exact("recovered all exact scopes")
 t.Log("MA3201 exact expired packed-reader fallback and regenerated warm graphs=3")
}

'''+s[s.index('const ma3197OldCMake',lo):]
s=s.replace('_,pbytes:=lr873Build(t,packed,entries)','_,pbytes:=lr873Build(t,packed,entries)\n if pbytes>1<<20{t.Fatal("unexpected packed fixture size",pbytes)}')
c.write_text(s)
