from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
alt=(p.parent/'ma1458/src/ma1458_decode_test.go').read_text()
a=alt.index('func (m *manifestV1) ma1458Text')
b=alt.index('\nfunc ma1458Decode1',a)
provider=alt[a:b].replace('ma1458Text','ma1460Text')
a=base.index('func unmarshalManifest')
base=base[:a]+provider+'\n'+base[a:]
a='''m.materializeCompact(flags, uuidRaw, uuidText, versionRaw, versionText, ctype, ctypeText, etagRaw, etagText, parts,
			objectSum, kvs)'''
assert base.count(a)==1
base=base.replace(a,'if ma1460Mode&2!=0{m.ma1460Text(flags,uuidRaw,uuidText,versionRaw,versionText,ctype,ctypeText,etagRaw,etagText,parts,objectSum,kvs)}else{'+a+'}')
a='''sm := &servedManifest{man: man, sha: sha, sums: make([]byte, n*sha256.Size), ends: make([]int64, n)}'''
assert base.count(a)==1
base=base.replace(a,'''if ma1460Miss!=nil{ma1460Miss(n)}
		var sm *servedManifest
		if n==1 && ma1460Mode&1!=0 {
			box := new(struct{
				servedManifest
				single [sha256.Size]byte
				end [1]int64
			})
			sm=&box.servedManifest
			sm.man,sm.sha,sm.sums,sm.ends=man,sha,box.single[:],box.end[:]
		}else{
			sm = &servedManifest{man: man, sha: sha, sums: make([]byte, n*sha256.Size), ends: make([]int64, n)}
		}''')
a='func parseServedManifest(data'
assert base.count(a)==1
base=base.replace(a,'var ma1460Mode int\nvar ma1460Miss func(int)\n\n'+a)
(p/'src/zeros3.go').write_text(base)
