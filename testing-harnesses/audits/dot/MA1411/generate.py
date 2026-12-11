from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
ident=p.name
num=ident[2:]
prev='ma1403' if num=='1411' else 'ma1400'
s=(q/prev/'src/zeros3.go').read_text()
a='type packEncoding struct {'
assert s.count(a)==1
s=s.replace(a,a+'''
    // offlineRepack is set only by Store.repack, never by online carry.
    offlineRepack bool''')
a='type repackOptions struct {'
assert s.count(a)==1
s=s.replace(a,'''func (e packEncoding) useOfflineStageHandles() bool {
    return e.offlineRepack && !e.verifiedRaw
}

'''+a)
a='comp.stageLocalReads = enc.isolate && !enc.verifiedRaw'
assert s.count(a)==1
s=s.replace(a,'comp.stageLocalReads = enc.useOfflineStageHandles()')
a='''enc.isolate = true
	err := s.replacePacksLive(sel, live, opt.TargetBytes, enc, &res)'''
assert s.count(a)==1
i=s.index(a)
assert s.index('func (s *Store) repack(rr reachabilityResult, opt repackOptions)')<i
s=s.replace(a,'''enc.isolate = true
    enc.offlineRepack = true
	err := s.replacePacksLive(sel, live, opt.TargetBytes, enc, &res)''')
assert s.count('enc.offlineRepack = true')==1
(p/'src/zeros3.go').write_text(s)
suffix='stage_fd_ownership_linux_test.go'
t=(q/prev/'src'/(prev+'_'+suffix)).read_text().replace(prev.upper(),ident.upper())
t+=f'''

func TestMA{num}StageHandleScope(t *testing.T){{
    for _,tc:=range []struct{{name string; enc packEncoding; want bool}}{{
      {{"offline-normal",packEncoding{{offlineRepack:true,isolate:true}},true}},
      {{"online-default-nil-checkpoint",packEncoding{{isolate:true}},false}},
      {{"online-budgeted",packEncoding{{isolate:true,checkpoint:func()error{{return nil}}}},false}},
      {{"offline-verified-raw",packEncoding{{offlineRepack:true,isolate:true,verifiedRaw:true}},false}},
      {{"other-replacement",packEncoding{{Compress:true}},false}},
    }}{{
      if got:=tc.enc.useOfflineStageHandles();got!=tc.want{{t.Fatal(tc.name,got,tc.want)}}
    }}
}}
'''
(p/'src'/(ident+'_'+suffix)).write_text(t)
if num=='1411':
  t=(q/prev/'src/ma1403_stage_ownership_test.go').read_text().replace('MA1403','MA1411')
  (p/'src/ma1411_stage_ownership_test.go').write_text(t)
