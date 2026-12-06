"""Generate each exact schema implementation independently for native ablations."""
from pathlib import Path
import re,sys
src,lab,out=map(Path,sys.argv[1:4]);opts=set(sys.argv[4].split("+"))
if opts-{"encode","decode","sets","width","layout","flat","narrow","packed"}:raise ValueError(opts)
s=src.read_text();tested=lab.read_text();extra=(lab.parent/"extra120_test.go").read_text()
def fn(code,k):
    start=re.search(r"^func "+re.escape(k)+r"\(",code,re.M).start()
    end=start+re.search(r"^}\n",code[start:],re.M).end()
    return start,end
def replace(name,control):
    global s
    i,j=fn(s,name);a,b=fn(tested,control)
    s=s[:i]+tested[a:b].replace(f"func {control}(",f"func {name}(",1)+s[j:]
def inject(before,data):
    global s
    start=s.index(before)
    s=s[:start]+data+s[start:]
if opts & {"encode","decode"}:
    i=tested.index("type coded120 struct")
    j=tested.index("func directEncode120(",i)
    inject("func repCLDecodeCoded(",tested[i:j].replace("coded120","repCLRouteCode").replace("plan120","repCLRoutePlan"))
    if "encode" in opts:replace("repCLEncodeCoded","directEncode120")
    if "decode" in opts:replace("repCLDecodeCoded","directDecode120")
    s=s.replace("d := &plan120[c]","d := &repCLRoutePlan[c]")
if "packed" in opts:
    a=extra.index("var denseReverse120")
    b=extra.index("func packedEncode120",a)
    inject("func repCLEncodeCoded(",extra[a:b].replace("denseReverse120","repCLReverseTagEncoding"))
    u,v=fn(s,"repCLEncodeCoded");a,b=fn(extra,"packedEncode120")
    new=extra[a:b].replace("func packedEncode120(","func repCLEncodeCoded(").replace("denseReverse120","repCLReverseTagEncoding").replace("q&31-1","(q & 31)-1")
    s=s[:u]+new+s[v:]
if "sets" in opts or "flat" in opts:
    i=tested.index("type sets120 struct")
    j=tested.index("func widthCount120(",i)
    if "flat" in opts:
        a=extra.index("type flatRoutes120")
        b=extra.index("var narrowCols120",a)
        inject("func repCLSetTables(",extra[a:b].replace("flatRoutes120","repCLFlatRoutes").replace("flat120","repCLFlatTableSets").replace("flatSet120","repCLPackedRoute"))
    else:
        inject("func repCLSetTables(",tested[i:j].replace("sets120","repCLPackedSets").replace("knownSets120","repCLKnownSets").replace("getTables120","repCLPackedRoute"))
    i,j=fn(s,"(c *repCLCtx) rowIndexEx")
    body=s[i:j]
    assert body.count("tables := repCLSetTables(set)")==1
    body=body.replace("tables := repCLSetTables(set)","tables := repCLPackedRoute(set)")
    assert body.count("for _, t := range tables {")==2
    body=body.replace("for _, t := range tables {","for _, table := range tables {\n        t:=int(table)")
    s=s[:i]+body+s[j:]
if opts & {"width","layout","narrow"}:
    i,j=fn(s,"(f *repCLFile) parseTables")
    body=s[i:j]
    if "width" in opts:
        start=body.index("\tfor c := 0; c < repCLNumCoded; c++ {")
        end=body.index("\tpos := t.Off + hdrLen",start)
        body=body[:start]+'''\tfor c := range repCLcoded {
            g := &repCLcoded[c]
            floor := uint32(1) << uint(16-g.bits)
            f.codedW[c] = 2
            for _, i := range g.tabs {
                if i >= 0 && f.Tables[i].Rows >= floor {
                    f.codedW[c] = 4
                    break
                }
            }
        }
'''+body[end:]
    if "layout" in opts:
        m=body.index("\tvar ncol int")
        n=body.index("\tfor i := 0; i < repCLNumTables; i++ {",m)
        body=body[:m]+'''\tvar widths [repCLLayoutWidths]uint8
        for i:=0;i<5;i++{widths[i]=uint8(i)}
        widths[5],widths[6],widths[7]=uint8(f.strW),uint8(f.guidW),uint8(f.blobW)
        for i,v:=range f.tabW{widths[8+i]=uint8(v)}
        for i,v:=range f.codedW{widths[8+repCLNumTables+i]=uint8(v)}
        cols := make([]repCLColLayout, repCLLayoutSelect.total)
'''+body[n:]
        a='schema := repCLschema[i]'; assert body.count(a)==1
        body=body.replace(a,'schema := repCLLayoutSelect.tab[i]')
        a='w := f.colWidth(c)';assert body.count(a)==1
        body=body.replace(a,'w := int(widths[c])')
    if "narrow" in opts:
        start=body.index("\tvar ncol int")
        end=body.index("\tfor i := 0; i < repCLNumTables; i++ {",start)
        body=body[:start]+"""	// The shared template is never borrowed by a parsed file. Each
        // file retains a private column backing array.
        narrow := f.strW==2 && f.guidW==2 && f.blobW==2
        if narrow {
            for _,v:=range f.tabW{if v!=2{narrow=false;break}}
        }
        if narrow {
            for _,v:=range f.codedW{if v!=2{narrow=false;break}}
        }
        var cols []repCLColLayout
        if narrow {cols=slices.Clone(repCLNarrowLayout.flat)} else {cols=make([]repCLColLayout,len(repCLNarrowLayout.flat))}
"""+body[end:]
        a="""		o := 0
		for j, c := range schema {
			w := f.colWidth(c)
			tb.Cols[j] = repCLColLayout{o, w}
			o += w
		}"""
        b="""		o := repCLNarrowLayout.size[i]
        if !narrow {
           o=0
           for j,c:=range schema {
               w:=f.colWidth(c)
               tb.Cols[j]=repCLColLayout{o,w}
               o+=w
           }
        }"""
        assert body.count(a)==1
        body=body.replace(a,b)
    s=s[:i]+body+s[j:]
    if "narrow" in opts:
        a=extra.index("var narrowCols120");b=extra.index("func shapeNarrow120",a)
        inject("func (f *repCLFile) parseTables(",extra[a:b].replace("narrowCols120","repCLNarrowLayout"))
    if "layout" in opts:
        a=tested.index("const dim120");b=tested.index("func shapeStock120",a)
        inject("func (f *repCLFile) parseTables(",tested[a:b].replace("dim120","repCLLayoutWidths").replace("planCols120","repCLLayoutPlan").replace("selects120","repCLLayoutSelect"))
out.write_text(s)
