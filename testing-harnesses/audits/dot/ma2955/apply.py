from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) agAppendHooksEach(")
b=s.index("// agWrite",a)
w=s[a:b]
i=w.index("\tfor len(frames) > 0 {")
j=w.index("\t\tif err := s.agWrite",i)
w="""func (s *Store) ma2955AppendPull(next func() ([]byte,error), synced func(int)error) error {
"""+w[w.index("\tfor _, d := range"):i]+"""	pending,err:=next()
	if err!=nil{return err}
	for pending!=nil {
		g,err:=s.agActive()
		if err!=nil{return err}
		var buf []byte
		var ents []agEnt
		off:=g.end
		for pending!=nil && (len(ents)==0 || off+int64(len(pending))<=agTargetBytes) {
			kind,p,n,ok:=agParse(pending)
			if !ok {return errAG}
			ents=append(ents,agEnt{agFrameSHA(kind,p),agLoc{g.seq,off,n,kind}})
			buf=append(buf,pending...)
			off+=n
			pending,err=next()
			if err!=nil{return err}
		}
"""+w[j:]
i=w.index("\tif check != nil {");j=w.index("\tx := &s.auth.ag",i);w=w[:i]+w[j:]
w=w.replace("s.agWrite(g, buf, g.end, pub)","s.agWrite(g, buf, g.end, false)")
for v in ["hookAuthBeforeRename","hookAuthAfterRename"]:
 w=w.replace("\t\tif pub {\n\t\t\tfireTestHook("+v+")\n\t\t}\n","")
assert "pub" not in w
s=s[:b]+w+s[b:]
a=s.index("func (s *Store) agRegroupLocked(")
b=s.index("// agUngroup writes",a)
w=s[a:b]
def swap(old,new):
 global w
 assert w.count(old)==1,old
 w=w.replace(old,new,1)
swap("func (s *Store) agRegroupLocked(", "var ma2955Bounded atomic.Bool\n\nfunc (s *Store) agRegroupLocked(")
swap("\tvar frames [][]byte","\tbounded:=ma2955Bounded.Load()\n\tvar digests [][32]byte\n\tvar frames [][]byte")
swap("\t\tframes = append(frames, agFrame(agRecordFrame, data))","\t\tif bounded {digests=append(digests,sha256.Sum256(data))}else{frames=append(frames,agFrame(agRecordFrame,data))}")
swap("if len(frames) > 0 {", "if len(moved) > 0 {")
i=w.index("\t\tif err := s.agAppendHooksEach")
j=w.index("\n\t}\n\tif err := s.agUnlinkLegacy(stale",i)
w=w[:i]+"""		synced:=func(n int)error{
			err:=s.agUnlinkLegacy(moved[nMoved:nMoved+n],dirs)
			nMoved+=n
			return err
		}
		var err error
		if bounded {
			i:=0
			err=s.ma2955AppendPull(func()([]byte,error){
				if i==len(moved){return nil,nil}
				sha:=moved[i]
				data,e:=agReadLegacyRecord(s.authPath(sha),&scratch)
				if scratch.Cap()>256<<10{scratch=bytes.Buffer{}}
				if e!=nil{return nil,e}
				if sha256.Sum256(data)!=digests[i] {return nil,fmt.Errorf("%w: validated legacy body changed during regroup",errAG)}
				i++
				return agFrame(agRecordFrame,data),nil
			},synced)
		}else{
			err=s.agAppendHooksEach(frames,nil,false,synced)
		}
		if err!=nil{_=agSyncLegacyDirs(dirs);return err}
"""+w[j:]
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
