#!/usr/bin/env python3
"""Build a standalone view of stock prefix admission versus tested exact encoding."""
from pathlib import Path
import sys
engine, gate, dst=map(Path,sys.argv[1:])
def extract(text,name):
    start=text.index('func '+name+'(')
    end=text.index('\nfunc ',start)
    f=text[start:end]
    final=f.rfind('\n}')
    assert final>0
    return f[:final+2]
text='''package main
import (
    "bufio"
    "encoding/binary"
    "fmt"
    "math"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)
'''+extract(engine.read_text(),'lzrcWorthTrying')+'\n'+extract(gate.read_text(),'repeat92')+'''
func num(s string)int { x,e:=strconv.Atoi(s); if e!=nil{panic(e)}; return x }
func main(){
    f,e:=os.Open(os.Args[2]);if e!=nil{panic(e)};defer f.Close()
    scan:=bufio.NewScanner(f)
    cache:=map[string][]byte{}
    for scan.Scan(){
        x:=strings.Split(scan.Text(),"\\t")
        if len(x)!=14||x[0]!="GATE92"||x[1]=="control"||x[5]!="stock"{continue}
        name:=x[3]
        data,ok:=cache[name]
        if !ok {data,e=os.ReadFile(filepath.Join(os.Args[1],name+".bin"));if e!=nil{panic(e)};cache[name]=data}
        n,off:=num(x[6]),num(x[4])
        data=data[off:off+n]
        w:=min(16384,n)
        p,z:=data[:w],data[n-w:]
        front,tail:=lzrcWorthTrying(p),lzrcWorthTrying(z)
        match:=repeat92(p)
        full:=repeat92(data)
        fmt.Printf("ADMIT92\\t%s\\t%s\\t%s\\t%d\\t%d\\t%d\\t%t\\t%t\\t%t\\t%t\\n",x[1],x[2],name,off,n,num(x[7]),front,tail,match,full)
    }
    if e=scan.Err();e!=nil{panic(e)}
}
'''
dst.write_text(text)
