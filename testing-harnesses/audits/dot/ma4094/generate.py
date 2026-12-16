from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func xdEncodeFramed(')
j=s.index('// xdRecode',i)
p=s[i:j]

def put(old,new,count=1):
    global p
    assert p.count(old)==count,(old,p.count(old),count)
    p=p.replace(old,new)

put('var at int64\n\tcloseFrame', '''var at int64
    progLen:=0
    vlen:=func(v uint64)int{return (bits.Len64(v|1)+6)/7}
    emitCopy:=func(dst []byte,op xdOp)[]byte{
        dst=binary.AppendUvarint(append(dst,1),uint64(op.base))
        dst=binary.AppendUvarint(dst,uint64(op.off))
        return binary.AppendUvarint(dst,uint64(op.n))
    }
    closeFrame''')
put('frames = append(frames, cur)\n\t\tcur = xdEncFrame{tpos: at}', '''if ma4070Mode==1{
        cur.prog=make([]byte,0,progLen)
        for _,op:=range cur.ops{
            if op.base<0{
                cur.prog=binary.AppendUvarint(append(cur.prog,0),uint64(op.n))
                cur.prog=append(cur.prog,op.lit...)
            }else{
                cur.prog=emitCopy(cur.prog,op)
            }
        }
        if len(cur.prog)!=progLen{panic("MA4070 frame size mismatch")}
    }
    frames = append(frames, cur)
    cur = xdEncFrame{tpos: at}
    progLen=0''')
put('len(cur.prog)', 'progLen', 7)
# Restore the experiment assertion after replacing old size observations.
put('if progLen!=progLen', 'if len(cur.prog)!=progLen')
put('''cur.prog = binary.AppendUvarint(append(cur.prog, 0), uint64(n))
				cur.lits = append(cur.lits, [2]int{progLen, progLen + n})
				cur.prog = append(cur.prog, lit[:n]...)''',
'''if ma4070Mode==1 {
                progLen+=1+vlen(uint64(n))
            }else{
                cur.prog=binary.AppendUvarint(append(cur.prog,0),uint64(n))
                progLen=len(cur.prog)
            }
            cur.lits=append(cur.lits,[2]int{progLen,progLen+n})
            if ma4070Mode==0{cur.prog=append(cur.prog,lit[:n]...)}
            progLen+=n''')
put('''cur.prog = binary.AppendUvarint(append(cur.prog, 1), uint64(b))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(op.off))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(op.n))''',
'''if ma4070Mode==1{
        progLen+=1+vlen(uint64(b))+vlen(uint64(op.off))+vlen(uint64(op.n))
    }else{
        cur.prog=binary.AppendUvarint(append(cur.prog,1),uint64(b))
        cur.prog=binary.AppendUvarint(cur.prog,uint64(op.off))
        cur.prog=binary.AppendUvarint(cur.prog,uint64(op.n))
        progLen=len(cur.prog)
    }''')
a0='for _, op := range ops {\n\t\tif op.base >= 0 && used[op.base] < 0 {'
b0="""literalBytes:=0
    for _, op := range ops {
        if ma4094Mode>=2&&op.base<0{literalBytes+=len(op.lit)}
        if op.base >= 0 && used[op.base] < 0 {"""
put(a0,b0)
put('var frames []xdEncFrame',"""deferred:=ma4094Mode==1 || ma4094Mode>=2&&literalBytes>=256<<10&&literalBytes>=len(target)/4
    if ma4094Mode==3{deferred=literalBytes>=256<<10&&literalBytes>=len(target)/2}
    var frames []xdEncFrame""")
p=p.replace('ma4070Mode==1','deferred').replace('ma4070Mode==0','!deferred')
b.write_text(s[:i]+p+s[j:])
