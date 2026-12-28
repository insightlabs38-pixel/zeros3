import pathlib,sys,subprocess,hashlib
base=pathlib.Path(sys.argv[1]);prev=pathlib.Path(sys.argv[2]);study=pathlib.Path(sys.argv[3]);s=prev.read_text()
def one(a,b):
 global s
 n=s.count(a)
 if n!=1:raise RuntimeError(f'anchor count {n}: {a[:130]}')
 s=s.replace(a,b,1)
one('csegs    []rgSeg             // DF114: nested gzip/zstd spans of a concat\'s output (read model)', 'csegs    []rgSeg             // DF114: nested gzip/zstd spans of a concat\'s output (read model)\n\tcramRead *cramReadFacts // exact CRAM read geometry, only for this kind')
one('csegs       []rgSeg    // DF114: a concat representation\'s nested gzip/zstd spans (a read replays those it overlaps)', 'csegs       []rgSeg    // DF114: a concat representation\'s nested gzip/zstd spans (a read replays those it overlaps)\n\tcramRead *rgCRAMReadModel // exact raw/RANS read components and replay')
one('if kind == repKindConcat {\n\t\t\t\t\trc.csegs = m.s.concatCodecSegs(root, mem)\n\t\t\t\t}', '''if kind == repKindConcat {
 rc.csegs = m.s.concatCodecSegs(root, mem)
 } else if kind == repAnalyzeCRAM {
 rc.cramRead, err = m.s.cramReadFacts(root, mem)
 if err != nil || rc.cramRead == nil { continue }
 }''')
a=s.index('func (g *rgGraph) repOpts(');z=s.index('\n// ---- DF110:',a);f=s[a:z]
old='g.layoutLinear(o, nd.size)\n\t\tnd.opts = append(nd.opts, o)'
assert f.count(old)==1
f=f.replace(old,'''g.layoutLinear(o, nd.size)
 if rc.cramRead != nil {
 var err error
 o.cramRead, err = g.cramReadModel(rc.cramRead)
 if err != nil { continue }
 }
 nd.opts = append(nd.opts, o)''')
s=s[:a]+f+s[z:]
one('if len(o.csegs) > 0 {\n\t\tt.replay += rgCodecSegsUS(o.csegs, a, b, t.whole)\n\t}', '''if o.cramRead != nil {
 o.cramRead.touch(a,b,t,depth)
 return
 }
 if len(o.csegs) > 0 {
 t.replay += rgCodecSegsUS(o.csegs, a, b, t.whole)
 }''')
# Existing authority records also need the exact model. Only inspect generic
# concat roots in stores with the new durable feature; pre-scan child kinds
# returns nil for ordinary preexisting concat roots without rANS.
one('if k, plain, err := g.s.repTopCodec(r.Root); err == nil && k != 0 {\n\t\t\tif g.pol.CompiledTransforms', '''if k, plain, err := g.s.repTopCodec(r.Root); err == nil && k != 0 {
 if k==repKindConcat && slices.Contains(g.s.formatSnapshot().Features,cramRANSFeature) {
 facts,e:=g.s.cramReadFacts(r.Root,nil)
 if e!=nil{return nil,e}
 if facts!=nil {
 o.cramRead,e=g.cramReadModel(facts)
 if e!=nil{return nil,e}
 }
 }
 if g.pol.CompiledTransforms''')
one('"%v|%d|%v|%v|csegs", g.model, g.block, rgReplayCost, rgSSTMemberWholeUS','"%v|%d|%v|%v|csegs|cram-read-v1|%g|%g|%g", g.model, g.block, rgReplayCost, rgSSTMemberWholeUS,cramReplayFixedUS,cramReplayPlainUS,cramReplayWireUS')
region='package main\n\n'+(study/'read-model.go.txt').read_text()
formatted=subprocess.run(['gofmt'],input=region,text=True,capture_output=True,check=True).stdout
s+='\n'+formatted.split('\n',2)[2]
out=study/'candidate-source.tmp';out.write_text(s)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(base),str(out)],capture_output=True,text=True)
assert r.returncode==1,(r.returncode,r.stderr)
(study/'native.patch').write_text(r.stdout);out.unlink()
print('exact one dependency',hashlib.sha256(base.read_bytes()).hexdigest(),'previous candidate',hashlib.sha256(prev.read_bytes()).hexdigest(),'patch lines',len(r.stdout.splitlines()))
