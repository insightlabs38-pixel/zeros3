#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
dest=Path(sys.argv[2]);modes=set(sys.argv[3:])
assert modes <= {"typed","record","import"}
def once(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
def edit(begin,end,fn):
 global s
 a=s.index(begin);b=s.index(end,a+1)
 s=s[:a]+fn(s[a:b])+s[b:]
if "record" in modes:
 once("func (r *authRecord) marshal() ([]byte, error) {",'''func (r *authRecord) marshal() ([]byte, error) {
	return r.marshalInto(nil)
}

// marshalInto applies the original validation and CRC with caller-private
// destination memory. The result is valid until that destination is reused.
func (r *authRecord) marshalInto(dst []byte) ([]byte, error) {''')
 once("b := append([]byte(authMagic), authRecVersion, r.Form, r.Depth)","b := append(dst[:0], authMagic...)\n\tb = append(b, authRecVersion, r.Form, r.Depth)")
 def slot(x,iter):
    assert x.count(iter)==1
    a=x.index(iter)
    x=x[:a]+"\tvar scratchRecord []byte\n"+x[a:]
    assert x.count("rb, err := r.marshal()")==1
    x=x.replace("rb, err := r.marshal()","rb, err := r.marshalInto(scratchRecord)")
    p=x.index("\n\t\t}",x.index("rb, err :="))+len("\n\t\t}")
    return x[:p]+"\n\t\tscratchRecord = rb"+x[p:]
 edit("func (s *Store) planAuthorityClosure(","\nfunc (s *Store) writeAuthorityClosure(",lambda x:slot(x,"\tfor _, r := range recs {"))
 edit("func (wire authClosureWire) write(","\nconst hookAuthImportChunks",lambda x:slot(x,"\tfor _, r := range wire.records {"))
if "typed" in modes:
 once("type authClosureWire struct {\n\trecords []*authRecord\n\tchunks  []chunkRef",
      "type authClosureWire struct {\n\trecords []*authRecord\n\tchunks  []authPiece")
 def typed(x):
    a=x.index("\t\trefs, err := s.authRecordChunks(r)")
    b=x.index("\n\t}\n\tif err := add(prefix",a)
    return x[:a]+'''		if r.Form != authFormRep {
			for _, p := range r.Pieces {
				if err := note(p.SHA,p.Len);err!=nil{return wire,err}
			}
			continue
		}
		refs, err := s.authRecordChunks(r)
		if err != nil {return wire,err}
		for _, c := range refs {
			sum, err := decodeHexSHA256(c.SHA256)
			if err != nil {return wire,errAuthCorrupt}
			if err:=note(sum,c.Length);err!=nil{return wire,err}
		}'''+x[b:]
 def note(x):
    p=x.index("\n",x.index("\tseen := map[[32]byte]bool{}"))
    return x[:p]+'''
	note := func(sum [32]byte,n int64)error{
		if n<=0 || n>maxSyncChunkBytes {return errAuthCorrupt}
		if seen[sum] || held[sum]{return nil}
		seen[sum]=true
		wire.chunks=append(wire.chunks,authPiece{sum,n})
		return add(int64(sha256.Size)+prefix(n)+n)
	}
'''.rstrip()+x[p:]
 edit("func (s *Store) planAuthorityClosure(","\nfunc (s *Store) writeAuthorityClosure(",lambda x: note(typed(x)))
 edit("func (wire authClosureWire) write(","\nconst hookAuthImportChunks",lambda x:
     x.replace("sum, _ := decodeHexSHA256(c.SHA256) // validated during planning","sum := c.SHA")
      .replace("c.Length","c.Len").replace("%s: %w","%x: %w").replace("c.SHA256[:12]","sum[:6]"))
if "import" in modes:
 def stage(x):
    assert x.count("\tvar pending int")==1 and x.count("\t\tdata := make([]byte, l)")==1
    return x.replace("\tvar pending int","\tvar pending int\n\tvar chunkScratch []byte").replace(
    "\t\tdata := make([]byte, l)",'''		if uint64(cap(chunkScratch))<l {
			chunkScratch=make([]byte,l)
		} else {
			chunkScratch=chunkScratch[:l]
		}
		// Both CAS paths consume the verified bytes into a staged file
		// synchronously; only the file, not the input slice, survives.
		data := chunkScratch''')
 edit("func (s *Store) importAuthorityClosure(","\ntype countingByteReader",stage)
dest.write_text(s)
