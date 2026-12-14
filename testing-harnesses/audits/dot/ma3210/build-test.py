from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3200/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text().replace('TestMA3200SharedPresenceHints','TestMA3210PackedGenerationFence').replace('\n "runtime"','').replace('\n "time"','')
old=' scopes:=[]string{"curl","cmake","libarchive"}'
assert s.count(old)==1
s=s.replace(old,''' priorIdentity:=rgBuildIdent
 defer func(){rgBuildIdent=priorIdentity}()
 generation:="packed-study-old"
 rgBuildIdent=func()(string,bool){return generation,true}
'''+old)
lo=s.index(' defer ma3197Shadow.Store(nil)')
s=s[:lo]+'''
 defer ma3197Shadow.Store(nil)
 defer ma3200RouteHints.Store(false)
 for _,x:=range entries{
  mustOK(t,os.Rename(filepath.Join(dir,x.name),filepath.Join(backup,x.name)))
 }
 ma3197Shadow.Store(idx);ma3200RouteHints.Store(true)
 generation="packed-study-new"
 for _,scope:=range scopes{
  for pass:=0;pass<2;pass++{
   ma3197ShadowHits.Store(0);ma3200PresenceHits.Store(0)
   p:=OptimizePolicy{};p.Prefix=scope+"/"
   g:=df24Graph(t,l.s,p); st:=g.pc.st
   if df24Sig(g)!=proofs[scope].digest||ma3197ShadowHits.Load()!=0||ma3200PresenceHits.Load()!=0{
     t.Fatal("old packed key survived generation switch",scope,pass)
   }
   if pass==0&&(g.encs==0||st.OptionMisses==0)||pass==1&&(g.encs!=0||st.OptionMisses!=0){
     t.Fatal("new generation did not regenerate then warm",scope,pass,g.encs,st)
   }
   t.Logf("MA3210 new generation scope=%s pass=%d encodes=%d option_misses=%d",scope,pass,g.encs,st.OptionMisses)
  }
 }
 generation="packed-study-old"
 for _,scope:=range scopes{
  ma3197ShadowHits.Store(0);ma3200PresenceHits.Store(0)
  p:=OptimizePolicy{};p.Prefix=scope+"/"
  g:=df24Graph(t,l.s,p)
  if df24Sig(g)!=proofs[scope].digest||ma3197ShadowHits.Load()==0||ma3200PresenceHits.Load()==0||g.encs!=0{
   t.Fatal("old generation could not use the still-exact read-only group",scope)
  }
 }
 l.exact("cache generation fences")
 t.Logf("MA3210 exact generation fences=3 retained_old_pack=%d",pbytes)
}

'''+s[s.index('const ma3197OldCMake',lo):]
c.write_text(s)
