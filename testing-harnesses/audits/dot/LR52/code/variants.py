from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()
def scope(s,a,b,fn):
    i=s.index(a); j=s.index(b,i+len(a))
    return s[:i]+fn(s[i:j])+s[j:]
def put(v,s):
    p=Path('tmp',v,'zeros3.go')
    p.parent.mkdir(parents=True,exist_ok=True)
    p.write_text(s)
def counts(s):
    def chunks(f):
        a='rg.Chunks = make([]repPQChunk, 0, min(n, 256))'
        b='''capacity := min(n, 256)
            // Only reserve a wider group if the remaining wire can fund at
            // least sixteen bytes per declared chunk. Keep a hard small cap.
            if n <= r.Remaining()/16 { capacity = min(n, 1024) }
            rg.Chunks = make([]repPQChunk, 0, capacity)'''
        assert a in f
        return f.replace(a,b,1)
    def columns(f):
        a='stack := []frame{{left: root.nch}}'
        b='''// Each schema entry was already parsed; cap the speculative leaf
    // reserve because internal nodes consume entries too.
    f.Columns = make([]repPQColumn,0,min(len(el)-1,f.lim.MaxColumns,1024))
    stack := []frame{{left: root.nch}}'''
        assert a in f
        return f.replace(a,b,1)
    s=scope(s,'func (f *repPQFile) parseRowGroup(', 'func repPQparseChunk(',chunks)
    return scope(s,'func (f *repPQFile) buildColumns(', 'func (f *repPQFile) parseRowGroup(',columns)
def intern(s):
    a=s.index('func (f *repPQFile) parseMeta(')
    b=s.index('func (f *repPQFile) validate(',a)
    f=s[a:b]
    f=f.replace('var elems []repPQschemaElem','var elems []repPQschemaElem\n var encodingLists repPQEncodingLists')
    f=f.replace('f.parseRowGroup(r, i)','f.parseRowGroup(r, i, &encodingLists)').replace(' idx int) (repPQRowGroup',' idx int, lists *repPQEncodingLists) (repPQRowGroup')
    f=f.replace('repPQparseChunk(r)','repPQparseChunk(r, lists)').replace('func repPQparseChunk(r *repTCReader)', 'func repPQparseChunk(r *repTCReader, lists *repPQEncodingLists)')
    f=f.replace('repPQparseColumnMeta(r, &c)','repPQparseColumnMeta(r, &c, lists)').replace('c *repPQChunk) error {','c *repPQChunk, lists *repPQEncodingLists) error {')
    old='''            for i := 0; i < n; i++ {
                v, err := r.I32()
                if err != nil {
                    return err
                }
                c.Encodings = append(c.Encodings, v)
            }'''.replace('            ','\t\t\t').replace('    ','\t')
    # Use the original boundary and preserve exactly which values are consumed.
    i=f.index('\t\t\tfor i := 0; i < n; i++ {',f.index('func repPQparseColumnMeta('))
    j=f.index('\t\t\treturn nil',i)
    f=f[:i]+'''            var temporary [64]int32
            for i := range temporary[:n] {
                v,err := r.I32()
                if err != nil { return err }
                temporary[i]=v
            }
            if len(c.Encodings)==0 && n!=0 && n<=4 {
                c.Encodings=lists.get(temporary[:n])
            } else if n>0 {
                // Repeated list fields preserve their original concatenation.
                // Confine writes to a new slice even when the first list was shared.
                c.Encodings=append(c.Encodings[:len(c.Encodings):len(c.Encodings)],temporary[:n]...)
            }
'''+f[j:]
    f='''// Common ordered encoding lists are immutable and shared only within an
// open footer. Limit the interning table independently of input table width.
type repPQEncodingLists map[[5]int32][]int32

func (lists *repPQEncodingLists) get(values []int32) []int32 {
    key:=[5]int32{int32(len(values))}
    copy(key[1:],values)
    if v,ok:=(*lists)[key];ok { return v }
    v:=slices.Clone(values)
    v=v[:len(v):len(v)]
    if len(*lists)<128 {
        if *lists==nil {*lists=make(repPQEncodingLists)}
        (*lists)[key]=v
    }
    return v
}

'''+f
    return s[:a]+f+s[b:]
def ordered(s):
    def fn(f):
        old='sort.SliceStable(cs, func(i, j int) bool { return cs[i].Start < cs[j].Start })'
        assert old in f
        f=f.replace('var cs []*repPQChunk','''total := 0
    for i := range f.RowGroups { total += len(f.RowGroups[i].Chunks) }
    cs := make([]*repPQChunk, 0, total)
    ordered := true
    var prev int64''',1)
        f=f.replace('cs = append(cs, &f.RowGroups[gi].Chunks[ci])','''c := &f.RowGroups[gi].Chunks[ci]
            if c.Start < prev { ordered = false }
            prev = c.Start
            cs = append(cs,c)''',1)
        f=f.replace(old,'if !ordered { '+old+' }',1)
        f=f.replace('out := []repPQSpan{{0, 4, repPQSpanMagic, nil}}','out := make([]repPQSpan, 1, total+3)\n out[0]=repPQSpan{0,4,repPQSpanMagic,nil}',1)
        return f
    return scope(s,'func (f *repPQFile) Spans(', 'type repPQPage struct',fn)
def tail(s):
    def fn(f):
        f=f.replace('lim = lim.norm()', '''return repPQOpenTail(r,size,lim,0)
}

func repPQOpenTail(r io.ReaderAt, size int64, lim repPQLimits, window int64) (*repPQFile,error) {
    lim = lim.norm()''',1)
        a=f.index('\tvar tail [8]byte')
        b=f.index('\tif string(tail',a)
        f=f[:a]+'''    var tail [8]byte
    var suffix []byte
    if window>=8 && size>12 {
        suffix=make([]byte,min(window,size-4))
        if err:=repPQreadFull(r,suffix,size-int64(len(suffix)));err==nil {
            copy(tail[:],suffix[len(suffix)-8:])
        } else { suffix=nil }
    }
    if suffix==nil {
        if err:=repPQreadFull(r,tail[:],size-8);err!=nil { return nil,err }
    }
'''+f[b:]
        f=f.replace('''if err := repPQreadFull(r, raw, size-8-fl); err != nil {
        return nil, err
    }'''.replace('        ','\t\t').replace('    ','\t'),'''if fl<=int64(len(suffix))-8 {
        copy(raw,suffix[int64(len(suffix))-8-fl:len(suffix)-8])
    } else if len(suffix)>8 {
        // Use the overlap instead of refetching it; fall back to the canonical
        // exact metadata read if the shorter prefix is unavailable.
        overlap:=len(suffix)-8
        if err:=repPQreadFull(r,raw[:int(fl)-overlap],size-8-fl); err==nil {
            copy(raw[int(fl)-overlap:],suffix[:overlap])
        } else if err:=repPQreadFull(r,raw,size-8-fl);err!=nil { return nil,err }
    } else if err:=repPQreadFull(r,raw,size-8-fl);err!=nil { return nil,err }''',1)
        assert 'overlap:=' in f
        return f
    return scope(s,'func repPQOpen(', 'type repPQschemaElem struct',fn)
put('counts',counts(s));put('intern',intern(s));put('ordered',ordered(s));put('tail',tail(s));put('selected',ordered(intern(counts(s))))
