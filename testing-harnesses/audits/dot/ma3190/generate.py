from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:])
s=src.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {\n\tr := nsReader{b: payload, strs: g.strs}\n\te := &objectEntry{contentType: r.ref()}','''func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
    e := new(objectEntry)
    if err:=g.decodeObjectInto(payload,e);err!=nil{return nil,err}
    return e,nil
}

func (g *nsGen) decodeObjectInto(payload []byte,e *objectEntry) error {
    r := nsReader{b: payload, strs: g.strs}
    e.contentType = r.ref()''')
sub('''		return nil, r.err
	}
	copy(e.manifestSHA256[:], r.take(sha256.Size))''','''		return r.err
	}
	copy(e.manifestSHA256[:], r.take(sha256.Size))''')
sub('''	if r.err != nil || len(r.b) != 0 || e.size < 0 {
		return nil, errNSCorrupt
	}
	return e, nil
}''','''	if r.err != nil || len(r.b) != 0 || e.size < 0 {
		return errNSCorrupt
	}
	return nil
}''')
sub('func decodeMetadataPage(data []byte)', 'var ma3190Mode atomic.Uint32\n\nfunc decodeMetadataPage(data []byte)')
sub('''	rows := make([]metadataPageEntry, 0, count)
	var last []byte''','''	rows := make([]metadataPageEntry, 0, count)
    var leaf []objectEntry
    mode:=ma3190Mode.Load()
    if level==0&&mode&2!=0{leaf=make([]objectEntry,count)}
	var last []byte''')
sub('''		key := append(bytes.Clone(last[:shared]), r.take(suffix)...)''','''        var key []byte
        if mode&1!=0{
            tail:=r.take(suffix)
            if r.err!=nil{return 0,nil,errors.New("invalid or unordered metadata row")}
            key=make([]byte,shared+len(tail))
            copy(key,last[:shared])
            copy(key[shared:],tail)
        } else {
            key=append(bytes.Clone(last[:shared]),r.take(suffix)...)
        }''')
sub('''			e, err := g.decodeObject(value)
			if err != nil {''','''            var e *objectEntry
            var err error
            if leaf!=nil{
                e=&leaf[i]
                err=g.decodeObjectInto(value,e)
            }else{
                e,err=g.decodeObject(value)
            }
			if err != nil {''')
out.write_text(s)
