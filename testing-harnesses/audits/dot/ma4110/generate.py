from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()

def section(name,nextname):
    i=s.index("func "+name+"(")
    j=s.index("func "+nextname+"(",i+1)
    return i,j,s[i:j]

def change(text,x,y):
    assert text.count(x)==1,x
    return text.replace(x,y)

def wrap(stem,rec):
    global s
    name='repSC'+stem+'Recipe'
    dec='(repSC'+stem+'Decoder) Decode'
    i,j,p=section(name,dec)
    old=f'func {name}(c *repCall) ([]byte, error) {{'
    p=change(p,old,f'''func {name}(c *repCall) ([]byte,error) {{
        rec,_,err:=ma4110{stem}Recipe(c)
        return rec,err
    }}
    func ma4110{stem}Recipe(c *repCall)([]byte,*{rec},error){{
    ''')
    p=p.replace('return nil,','return nil,nil,')
    kindName={'parquet':'Parquet','sst':'SST'}[stem]
    p=change(p,'rec := append([]byte(nil), c.Rep.Recipe...)','''var rec []byte
        if ma4110Mode&1!=0{
            for i,m:=range c.Rep.Members{
                if m.Role!=repStored{
                    return nil,nil,fmt.Errorf("%w: TYPENAME member %d is not a stored component",errRepCorrupt,i)
                }
            }
            rec=make([]byte,0,len(c.Rep.Recipe)+32*len(c.Rep.Members))
        }
        rec=append(rec,c.Rep.Recipe...)
    '''.replace('TYPENAME',kindName))
    p=change(p,'return rec, nil','return rec, parsed, nil')
    s=s[:i]+p+s[j:]

wrap('parquet','repPQRecipe')
wrap('sst','repSSRecipe')
i=s.index('func repSSDecodeRange(')
j=s.index('\nfunc ',i+1)
p=s[i:j]
p=change(p, 'if off < 0 || off > rec.Size {',"""return ma4110SSTParsedRange(w,rec,get,off,n,lim)
}

func ma4110SSTParsedRange(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits)(repSSRangeStats,error){
    var st repSSRangeStats
    if off < 0 || off > rec.Size {""")
s=s[:i]+p+s[j:]
i,j,p=section('repSCParquetRangeTo','repSCsstRecipe')
p=change(p,'rec, err := repSCparquetRecipe(c)','rec, parsed, err := ma4110parquetRecipe(c)')
old='return repPQDecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())'
p=change(p,old,'''if ma4110Mode&2!=0{
        return repPQdecodeRange(w,parsed,func(id repPQID)([]byte,error){return c.structuredGet(id)},off,n,repStructuredParquetLimits())
    }
    '''+old)
s=s[:i]+p+s[j:]
i,j,p=section('repSCReadSSTRange','repStructuredSSTLimits')
p=change(p,'rec, err := repSCsstRecipe(c)','rec, parsed, err := ma4110sstRecipe(c)')
old='st, err := repSSDecodeRange(&out, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())'
p=change(p,old,'''var st repSSRangeStats
    if ma4110Mode&2!=0{
        st,err=ma4110SSTParsedRange(&out,parsed,func(id repSSID)([]byte,error){return c.structuredGet(id)},off,n,repStructuredSSTLimits().norm())
    }else{
        st,err=repSSDecodeRange(&out,rec,func(id repSSID)([]byte,error){return c.structuredGet(id)},off,n,repStructuredSSTLimits())
    }''')
s=s[:i]+p+s[j:]
b.write_text(s)
