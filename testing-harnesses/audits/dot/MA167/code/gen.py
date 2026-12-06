#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type strIntern struct {');j=s.index('\n}',i)
s=s[:j]+'''
	partWitness167 []partWitness167
	partDigest167 map[[32]byte]string
	partFiles167 [2][]byte'''+s[j:]
i=s.index('func (s *Store) multipartPageRefs(')
j=s.index('\nconst multipartAdoptFeature',i)
f=s[i:j]
x='''	root, err := decodeHexSHA256(ref)'''
y='''	mode:=partMode167.Load()
	in:=s.replayIn
	var witness []chunkRef
	if in!=nil&&mode&1!=0 {
		for k,w:=range in.partWitness167{
			if w.key==ref&&w.size==size{
				witness=w.refs
				copy(in.partWitness167[1:k+1],in.partWitness167[:k])
				in.partWitness167[0]=w
				break
			}
		}
	}
	root, err := decodeHexSHA256(ref)'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''		body, err := readBoundedFile(path, journalPartPageLimit)'''
y='''		var body []byte
		var err error
		if in!=nil && mode&4!=0 {
			slot:=0
			if want==journalPartPageLeaf {slot=1}
			body,err=readRecipeScratch167(path,&in.partFiles167[slot])
		}else{body,err=readBoundedFile(path,journalPartPageLimit)}
		partPageReads167.Add(1)'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''	refs := make([]chunkRef, 0, count)'''
y='''	var refs []chunkRef
	if witness==nil {refs=make([]chunkRef,0,count)}
	seen:=0'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''		if n != min(count-len(refs), journalPartPageRows)'''
y='''		if n != min(count-seen, journalPartPageRows)'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''		for row := range slices.Chunk(body, journalPartPageRow) {'''
y='''		seen+=n
		if witness!=nil{continue}
		for row := range slices.Chunk(body, journalPartPageRow) {'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''			refs = append(refs, chunkRef{SHA256: hex.EncodeToString(row[:sha256.Size]), Length: length})'''
y='''			var digest string
			if in!=nil&&mode&2!=0{
				d:=[32]byte(row[:32]);digest=in.partDigest167[d]
				if digest==""{
					digest=hex.EncodeToString(row[:32])
					if len(in.partDigest167)<4096{
						if in.partDigest167==nil{in.partDigest167=make(map[[32]byte]string)}
						in.partDigest167[d]=digest
					}
				}
			}else{digest=hex.EncodeToString(row[:32])}
			refs=append(refs,chunkRef{SHA256:digest,Length:length})'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''	if len(refs) != count || total != size {'''
y='''	if witness!=nil{
		// Every root/leaf file above was read and authenticated again.
		// The cached decode is from these exact bytes at this size.
		if len(witness)!=count||seen!=count{return nil,errors.New("multipart page total disagrees with journal part")}
		refs,total=witness,size
	}
	if len(refs) != count || total != size {'''
assert f.count(x)==1;f=f.replace(x,y,1)
x='''		in.partPage, in.partSize, in.partRefs = ref, size, refs'''
y='''		in.partPage, in.partSize, in.partRefs = ref, size, refs
		if witness==nil&&mode&1!=0&&len(refs)<=1024{
			n:=max(1,int(mode>>8))
			if n>48{n=48}
			if len(in.partWitness167)>=n{in.partWitness167=in.partWitness167[:n-1]}
			in.partWitness167=append(in.partWitness167,partWitness167{})
			copy(in.partWitness167[1:],in.partWitness167)
			in.partWitness167[0]=partWitness167{ref,size,refs}
		}'''
assert f.count(x)==1;f=f.replace(x,y,1)
lib='''type partWitness167 struct {key string; size int64; refs []chunkRef}
var partMode167 atomic.Uint32
var partPageReads167 atomic.Int64
func readRecipeScratch167(path string,storage *[]byte)([]byte,error){
	f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
	if *storage==nil{*storage=make([]byte,journalPartPageLimit+1)}
	n,e:=io.ReadFull(f,*storage)
	if e==nil{return (*storage)[:n],nil}
	if e!=io.EOF&&e!=io.ErrUnexpectedEOF{return nil,e}
	return (*storage)[:n],nil
}
'''
sys.stdout.write(s[:i]+lib+f+s[j:])
