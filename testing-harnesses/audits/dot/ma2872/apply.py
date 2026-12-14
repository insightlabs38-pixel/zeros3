from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func openLocRun(');b=s.index('// spanN is span',a)
v=s[a:b].replace('func openLocRun(dir, name string, stats *locRunStats)', 'func ma2872OpenLocRun(dir,name string,stats *locRunStats,arm int)',1)
i=v.index('\traw := make([]byte, int(count)*2+nbk*4)')
j=v.index('\t// The table holds',i)
v=v[:i]+'''	var raw []byte
	r.fps=make([]uint16,r.count)
	r.tbl=make([]uint32,nbk+1)
	if arm&2==0{
		raw=make([]byte,int(count)*2+nbk*4)
		if _,err:=io.ReadFull(br,raw);err!=nil{return fail(err)}
		if crc32.Checksum(raw,castagnoliTable)!=binary.LittleEndian.Uint32(hdr[28:]){return fail(errors.New("fingerprint section checksum mismatch"))}
		for i:=range r.fps{r.fps[i]=binary.LittleEndian.Uint16(raw[i*2:])}
		for k:=1;k<=nbk;k++{r.tbl[k]=binary.LittleEndian.Uint32(raw[r.count*2+(k-1)*4:])}
	}else{
		buf:=make([]byte,min(64<<10,int(count)*2+nbk*4))
		check:=uint32(0)
		read:=0
		load:=func(n int)error{
			k,e:=io.ReadFull(br,buf[:n])
			if e==io.EOF&&read>0{e=io.ErrUnexpectedEOF}
			if e!=nil{return e}
			read+=k
			check=crc32.Update(check,castagnoliTable,buf[:n])
			return nil
		}
		for k:=0;k<r.count;{
			n:=min(len(buf)/2,r.count-k)
			if e:=load(2*n);e!=nil{return fail(e)}
			for j:=range n{r.fps[k+j]=binary.LittleEndian.Uint16(buf[j*2:])}
			k+=n
		}
		for k:=1;k<=nbk;{
			n:=min(len(buf)/4,nbk-k+1)
			if e:=load(4*n);e!=nil{return fail(e)}
			for j:=range n{r.tbl[k+j]=binary.LittleEndian.Uint32(buf[j*4:])}
			k+=n
		}
		if check!=binary.LittleEndian.Uint32(hdr[28:]){return fail(errors.New("fingerprint section checksum mismatch"))}
	}
'''+v[j:]
v=v.replace('\tr.tbl = make([]uint32, nbk+1)\n','',1)
v=v.replace('\t\tr.tbl[b] = binary.LittleEndian.Uint32(raw[r.count*2+(b-1)*4:])\n','',1)
v=v.replace('\trows := 0\n','\trows := 0\n\tif arm&1!=0&&np!=0{r.packs=make([]locRunPack,0,int(np))}\n',1)
Path(sys.argv[2]).write_text(s[:b]+v+s[b:])
