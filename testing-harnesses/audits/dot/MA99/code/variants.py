from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:3]); modes=set(sys.argv[3:]);s=base.read_text()
def edit(fn,a,b):
 global s
 start=s.index('func '+fn+'(')
 end=s.find('\nfunc ',start+1)
 assert end>start
 p=s[start:end]; assert p.count(a)==1,(fn,a,p.count(a))
 s=s[:start]+p.replace(a,b)+s[end:]
if "once" in modes:
 edit("repSSDecodeRange",'''if off < 0 || off > rec.Size {''','''return repSSDecodeParsedRange(w,rec,get,off,n,lim)
}
func repSSDecodeParsedRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off,n int64, lim repSSLimits) (repSSRangeStats,error) {
	var st repSSRangeStats
	if off < 0 || off > rec.Size {''')
 edit("repSCsstRecipe",'''([]byte, error) {''','''(*repSSRecipe, error) {''')
 edit("repSCsstRecipe",'''rec := append([]byte(nil), c.Rep.Recipe...)''','''rec := make([]byte,len(c.Rep.Recipe),len(c.Rep.Recipe)+32*len(c.Rep.Members))
	copy(rec,c.Rep.Recipe)''')
 edit("repSCsstRecipe",'''return rec, nil''','''return parsed, nil''')
 edit("(repSCsstDecoder) Decode",'''return repSSDecode(c.W, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, repStructuredSSTLimits())''','''_, err = repSSDecodeParsedRange(c.W, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, 0,-1,repStructuredSSTLimits().norm())
	return err''')
 edit("repSCReadSSTRange",'''st, err := repSSDecodeRange(&out, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())''','''st, err := repSSDecodeParsedRange(&out, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits().norm())''')
if "linear" in modes:
 fn="repSSDecodeParsedRange" if "once" in modes else "repSSDecodeRange"
 edit(fn,'''// physical offsets of the blocks
	starts := make([]int64, len(rec.Blocks)+1)
	for i := range rec.Blocks {
		starts[i+1] = starts[i] + int64(rec.Blocks[i].CSize) + repSStrailerLen
	}
	first := sort.Search(len(rec.Blocks), func(i int) bool { return starts[i+1] > off })''','''// A representation is decoded once per range. Locate the first
	// overlapping physical block and record ordinal in one bounded pass.
	var first int
	var pos, r0 int64
	for first < len(rec.Blocks) {
		b := &rec.Blocks[first]
		next := pos + int64(b.CSize) + repSStrailerLen
		if next > off {
			break
		}
		pos = next
		r0 += int64(b.Entries)
		first++
	}''')
 edit(fn,'''var r0 int64
		for i := 0; i < first; i++ {
			r0 += int64(rec.Blocks[i].Entries)
		}
		// locate''','''// locate''')
 edit(fn,'''pos := starts[first]
	lastBlock := -1''','''lastBlock := -1''')
if "hash" in modes:
 edit("(b *repBuilder) putBlob",'''sum := sha256.Sum256(data)
	if len(data) == 0 {''','''return b.putBlobVerified(data,sha256.Sum256(data))
}

// putBlobVerified requires a SHA already checked against this synchronous
// byte slice. The caller must not mutate data while storing it.
func (b *repBuilder) putBlobVerified(data []byte, sum [32]byte) ([32]byte,error) {
	if len(data) == 0 {''')
 edit("(b *repBuilder) encodeStructured",'''got, err := b.putBlob(data)''','''got, err := b.putBlobVerified(data,id)''')
if "links" in modes:
 assert "once" in modes
 edit("repSSParseRecipe",'''lim = lim.norm()
	if int64(len(b)) > lim.MaxRecipe {''','''return repSSParseRecipeParts(b,nil,false,lim)
}
func repSSParseRecipeParts(b []byte, members []repMember, split bool, lim repSSLimits) (*repSSRecipe,error) {
	lim = lim.norm()
	size := int64(len(b))
	if split {
		size += 32*int64(len(members))
	}
	if size > lim.MaxRecipe {''')
 edit("repSSParseRecipeParts",'''if uint64(len(b)-r.pos) != 32*uint64(n) {''','''if split {
		if r.pos != len(b) || len(members) != n {
			return nil, repSSrecipeErr("invalid split SST digest table")
		}
		rec.Digests=make([]repSSID,n)
		for i,m:=range members {
			rec.Digests[i]=m.SHA
		}
		return rec,nil
	}
	if uint64(len(b)-r.pos) != 32*uint64(n) {''')
 edit("repSCsstRecipe",'''rec := make([]byte,len(c.Rep.Recipe),len(c.Rep.Recipe)+32*len(c.Rep.Members))
	copy(rec,c.Rep.Recipe)
	for i := range c.Rep.Members {''','''for i := range c.Rep.Members {''')
 edit("repSCsstRecipe",'''rec = append(rec, c.Rep.Members[i].SHA[:]...)
	}
	parsed, err := repSSParseRecipe(rec, repStructuredSSTLimits())''','''}
	parsed, err := repSSParseRecipeParts(c.Rep.Recipe,c.Rep.Members,true,repStructuredSSTLimits())''')
out.write_text(s)
if "borrow" in modes:
 assert "links" in modes
 x='''Digests         []repSSID // groups x streams..., then the tail
}'''
 y='''Digests         []repSSID // groups x streams..., then the tail
	membersRef      []repMember // immutable for the lifetime of this decoded invocation
}
func (r *repSSRecipe) digestCount() int {
	if r.membersRef!=nil { return len(r.membersRef) }
	return len(r.Digests)
}
func (r *repSSRecipe) digestAt(i int) repSSID {
	if r.membersRef!=nil { return r.membersRef[i].SHA }
	return r.Digests[i]
}'''
 assert s.count(x)==1;s=s.replace(x,y)
 edit("repSSParseRecipeParts",'''rec.Digests=make([]repSSID,n)
		for i,m:=range members {
			rec.Digests[i]=m.SHA
		}''','''rec.membersRef=members''')
 edit("(c *repSScursor) load",'''c.rec.Digests[g*c.S+s]''','''c.rec.digestAt(g*c.S+s)''')
 edit("repSSDecodeParsedRange",'''rec.Digests[bi]''','''rec.digestAt(bi)''')
 edit("repSSDecodeParsedRange",'''rec.Digests[len(rec.Digests)-1]''','''rec.digestAt(rec.digestCount()-1)''')
 x='''for _, d := range r.Digests {
		b = append(b, d[:]...)
	}
	s.Digests = int64(len(r.Digests) * 32)'''
 y='''for i:=0;i<r.digestCount();i++ {
		id:=r.digestAt(i)
		b=append(b,id[:]...)
	}
	s.Digests=int64(r.digestCount()*32)'''
 edit("(r *repSSRecipe) Marshal",x,y)
 out.write_text(s)
