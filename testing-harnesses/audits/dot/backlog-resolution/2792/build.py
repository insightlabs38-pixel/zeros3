from pathlib import Path
import difflib
s=Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('func agReadSeal(')
b=s.index('\n// agScan',a)
old=s[a:b]
Path('studies/2792/stock_oracle_test.go').write_text('package main\nimport("os";"encoding/binary")\n'+old.replace('func agReadSeal(', 'func agReadSealStock2792(',1))
needle='p = p[k:]\n\tprev := int64(agHeaderLen)'
assert old.count(needle)==1
new=old.replace(needle,'''p = p[k:]
	// The verified seal gives the exact row count. Bound only the initial
	// allocation hint by the normal group geometry; larger historic groups
	// continue to grow normally and have exactly the same validation.
	if cnt > 0 {
		ents = make([]agEnt, 0, int(min(cnt, uint64((1<<20)/34))))
	}
	prev := int64(agHeaderLen)''',1)
changed=s[:a]+new+s[b:]
Path('studies/2792/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),changed.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
t=Path('studies/2790/regression_test.go').read_text().replace('TestBacklogGroupedSealSizing2790','TestBacklogGroupedSealNative2792')
t=t.replace('agReadSealSized2790','agReadSealCANDIDATE').replace('agReadSeal(','agReadSealStock2792(').replace('agReadSealCANDIDATE','agReadSeal')
# Add direct empty native seal (no rows), and a healthy unsealed group control.
t=t.replace('"crypto/sha256"', '"crypto/sha256"\n"encoding/binary"\n"path/filepath"')
t=t.replace('must(s.Close())', '''// Actual empty sealed file from native format writer; no row allocation.
	emptyPath := filepath.Join(t.TempDir(),"empty.zrg")
	empty := append(agHeader(1),agFrame(agSealFrame,agSealPayload(nil))...)
	empty = binary.LittleEndian.AppendUint64(empty, uint64(agHeaderLen))
	empty = append(empty,agTrailMagic...)
	must(os.WriteFile(emptyPath,empty,0600))
	ef,e:=os.Open(emptyPath);must(e)
	emptyStock,endStock,okStock:=agReadSealStock2792(ef,1,int64(len(empty)))
	emptyNew,endNew,okNew:=agReadSeal(ef,1,int64(len(empty)));must(ef.Close())
	if !okStock||!okNew||endStock!=endNew||emptyStock!=nil||emptyNew!=nil{t.Fatal("empty native seal semantics")}
	// Reopen also a normal unsealed group after the measured sealed groups.
	for i:=8192;i<8208;i++{data:=raw[i*1024:(i+1)*1024];key:=fmt.Sprintf("key-%05d",i)
	 _,e=s.PutObject("fixture",key,data,"",nil);must(e)
	 _,m,e:=s.HeadObject("fixture",key);must(e);must(s.authEnsurePin(&authObj{sha:sha256.Sum256(data),man:m,bucket:"fixture",key:key}))
	}
	must(s.Close())''',1)
t=t.replace('if len(seqs) < 3 {','''s.auth.ag.mu.RLock()
	active:=s.auth.ag.groups[s.auth.ag.last]
	if active==nil||active.sealed||len(active.ents)!=16{t.Fatal("actual active group control")}
	s.auth.ag.mu.RUnlock()
	if len(seqs) < 3 {''')
Path('studies/2792/regression_test.go').write_text(t)
