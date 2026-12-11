from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
base=(q/'recovery-df7172/src/zeros3.go').read_text()
trial=(q/'ma1359/src/zeros3.go').read_text()
a='func (srv *Server) handleListObjectsV2'
b='// Experiment gate only;'
c='// xmlAppendListKey'
def cut(s,a,b):
 i=s.index(a);return s[i:s.index(b,i)]
old=cut(base,a,c)
handler=cut(trial,a,b)
i=handler.index('if ma1359Enabled.Load()')
j=handler.index('for i, obj := range page.contents',i)
handler=handler[:i]+'''groupedTimes,groupedErrors=srv.store.listBatchManifestTimes(page,h)
 '''+handler[j:]
i=trial.index('func (s *Store) ma1359BatchTimes')
j=trial.index(c,i)
helper='''// listBatchManifestTimes reorders only internal lookup work when
// the configured descriptor cache is small and repeated churn is
// likely. Errors and response fields are still read in key order.
'''+trial[i:j].replace('ma1359BatchTimes','listBatchManifestTimes')
i=helper.index('var first [65]int32')
j=helper.index('type key struct',i)
helper=helper[:i]+'''    window:=min(len(page.contents),2*slots)
    crowded:=func(at int)bool{
       var first [65]int32
       n:=0
       for _,obj:=range page.contents[at:at+window]{
          pos,ok:=st.lookup(obj.entry.manifestSHA256)
          if !ok||slices.Contains(first[:n],pos.pack){continue}
          first[n]=pos.pack;n++
          if n>slots{return true}
       }
       return false
    }
    // A scattered beginning alone does not establish repeated churn.
    if !crowded((len(page.contents)-window)/2)||!crowded(0){return nil,nil}
'''+helper[j:]
assert base.count(old)==1
(p/'src/zeros3.go').write_text(base.replace(old,handler+'\n'+helper))
t=(q/'ma1359/src/ma1359_signed_list_linux_test.go').read_text().replace('MA1359','MA1360')
a='ma1359Enabled.Store(mode)\n\t\t\tdefer ma1359Enabled.Store(false)'
assert a in t
t=t.replace(a,'')
a='t.Run(fmt.Sprint("adaptive=", mode), func(t *testing.T) {'
t=t.replace(a,a+'\n if mode {t.Setenv("ZEROS3_PACK_FDS","16")}else{t.Setenv("ZEROS3_PACK_FDS","256")}')
# Check whether the exact production guard activates once on either layout.
a='want := read()'
t=t.replace(a,'''want := read()
       page,e:=s.ListObjectsV2("b","","","",1000);mustOK(t,e)
       times,_:=s.listBatchManifestTimes(page,&packHandles{fds:&s.fds})
       if (times!=nil)!=mode {t.Fatal("unexpected locality gate",mode)}''')
(p/'src/ma1360_test.go').write_text(t)
