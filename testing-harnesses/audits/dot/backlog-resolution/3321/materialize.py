import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
# Native dataset description records the annotation and dimensions while
# maintaining physical list/struct type names for explicit Iceberg V2 fallback.
a='''type dsType struct {
\tname string // of primitives; struct, list, map
\tsub  []dsField
\tbad  bool''';b=a+'''\n fixedVector int64 // actual FINITE_VECTOR annotation; physical name remains list\n logicalFile bool  // actual FILE annotation; physical name remains struct''';assert s.count(a)==1;s=s.replace(a,b)
a='''\tvar b strings.Builder
\tb.WriteString(t.name + "<")''';b='''\tvar b strings.Builder
    if t.fixedVector>0{fmt.Fprintf(&b,"finite_vector(%d)<",t.fixedVector)}else if t.logicalFile{b.WriteString("file<")}else{b.WriteString(t.name+"<") }''';# limit this change to dsType.String
start=s.index('func (t *dsType) String() string');end=s.index('\nfunc ',start+3);q=s[start:end];assert q.count(a)==1;q=q.replace(a,b);s=s[:start]+q+s[end:]
start=s.index('func (b *pqSchema) field(');end=s.index('// pqLeaf names',start);q=s[start:end]
a='''\tn, _ := tcGet[int64](e, 5)
\tinner := repeated || rep || is(3, 3) || is(2, 1)''';b='''\tn, _ := tcGet[int64](e, 5)
    // New FINITE_VECTOR writers use the canonical LIST physical structure;
    // old table-format readers must not invent a struct around the list.
    // Preserve its dimension only when the metadata and shape are known.
    vector,dim:=false,int64(0)
    if logical!=nil&&len(*logical)==1&&(*logical)[0].id==20{vector=true;if a,ok:=(*logical)[0].v.(*tcFields);ok&&len(*a)==1{dim,_=tcGet[int64](a,1)}}
    file:=logical!=nil&&len(*logical)==1&&(*logical)[0].id==19
\tinner := repeated || rep || is(3, 3) || is(2, 1) || vector''';assert q.count(a)==1;q=q.replace(a,b)
a='''\tf.typ = g
\t// Lists and maps are three levels: the field, a repeated group, and in it the element, or key and value.
\tswitch lists, maps := is(3, 3),''';b='''\tf.typ = g
    if file&&kind!=2{if a,ok:=(*logical)[0].v.(*tcFields);ok&&len(*a)==0{g.logicalFile=true}}
\t// Lists and maps are three levels: the field, a repeated group, and in it the element, or key and value.
\tswitch lists, maps := is(3, 3)||vector,''';assert q.count(a)==1;q=q.replace(a,b)
a='''\t\tif lists && len(in.sub) == 1 {
\t\t\tx := in.sub[0]
\t\t\tx.name = "element"
\t\t\tf.typ = &dsType{name: "list", sub: []dsField{x}}''';b='''\t\tif lists && len(in.sub) == 1 {
\t\t\tx := in.sub[0]
        original:=x.name;x.name = "element"
\t\t\tf.typ = &dsType{name: "list", sub: []dsField{x}}
        if vector&&dim>0&&kind!=2&&g.sub[0].name=="list"&&original=="element"&&!x.optional&&len(x.typ.sub)==0&&(!hasConv||conv==3){
            leaf:=b.elems[b.at-1];phys,ok:=tcGet[int64](leaf,1);logical,hasLogical:=tcGet[*tcFields](leaf,10);conv,hasConv:=tcGet[int64](leaf,6);id:=int16(0);if hasLogical&&len(*logical)==1{id=(*logical)[0].id}
            allowed:=false;switch phys{case repPQTBoolean,repPQTFloat,repPQTDouble:allowed=!hasLogical&&!hasConv;case repPQTInt32,repPQTInt64:allowed=hasLogical&&(id==5||id==10)||!hasLogical&&(!hasConv||conv==5||conv>=11&&conv<=18);case repPQTFixedLen:allowed=hasLogical&&(id==5||id==15)||!hasLogical&&hasConv&&conv==5};if ok&&allowed{f.typ.fixedVector=dim}
        }''';assert q.count(a)==1;q=q.replace(a,b);s=s[:start]+q+s[end:]
a='''\tt := *f.typ
\tt.sub = nil
\tif t.bad {''';b='''\tt := *f.typ
\tt.sub = nil
    // Iceberg format 2 can describe only the physical fallback. Do not
    // carry a FILE or FINITE_VECTOR logical promise into its schema.
    t.fixedVector=0;t.logicalFile=false
\tif t.bad {''';assert s.count(a)==1;s=s.replace(a,b)
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
