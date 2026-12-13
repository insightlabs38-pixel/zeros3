from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) ma2854Bind(');b=s.index('// build derives runs',a)
v=s[a:b].replace(') ma2854Bind(files []packInventoryFile)',') ma2857Bind(files []packInventoryFile, bits int)',1)
i=v.index('\tbyKey :=')
j=v.index('\tvar runs',i)
v=v[:i]+'\tlookup := ma2857Lookup(files,bits)\n'+v[j:]
v=v.replace('byKey[key]','lookup(key)')
v=v.replace('a := &accts[byKey[locPackKey{f.t, strings.TrimSuffix(f.name, packFileSuffix)}]]','fi, _ := lookup(locPackKey{f.t, strings.TrimSuffix(f.name, packFileSuffix)})\n\t\ta := &accts[fi]')
assert 'byKey' not in v
new='''func ma2857Nibble(c byte) (int, bool) {
	if c >= '0' && c <= '9' { return int(c-'0'),true }
	if c >= 'a' && c <= 'f' { return int(c-'a')+10,true }
	return 0,false
}

func ma2857Bucket(t tier,id string)(int,bool){
	if t>=numTiers || len(id)!=64 {return 0,false}
	a,aa:=ma2857Nibble(id[0])
	b,bb:=ma2857Nibble(id[1])
	c,cc:=ma2857Nibble(id[2])
	return (int(t)<<12)|(a<<8)|(b<<4)|c,aa&&bb&&cc
}

func ma2857Lookup(files []packInventoryFile, bits int)func(locPackKey)(int,bool){
	base:= func()func(locPackKey)(int,bool){
		m:=make(map[locPackKey]int,len(files))
		for i,f:=range files{
			m[locPackKey{f.t,strings.TrimSuffix(f.name,packFileSuffix)}]=i
		}
		return func(k locPackKey)(int,bool){i,ok:=m[k];return i,ok}
	}
	if bits==0 || len(files)>packIdxMask {return base()}
	for i,f:=range files{
		if !strings.HasSuffix(f.name,packFileSuffix){return base()}
		id:=strings.TrimSuffix(f.name,packFileSuffix)
		if _,valid:=ma2857Bucket(f.t,id);!valid{return base()}
		if i>0 {p:=files[i-1];if f.t<p.t || (f.t==p.t && f.name<p.name){return base()}}
	}
	var fence []uint32
	if bits==12 {
		fence=make([]uint32,int(numTiers)*(1<<12)+1)
		j:=0
		for i,f:=range files{
			p,_:=ma2857Bucket(f.t,strings.TrimSuffix(f.name,packFileSuffix))
			for j<=p {fence[j]=uint32(i);j++}
		}
		for j<len(fence){fence[j]=uint32(len(files));j++}
	}
	return func(k locPackKey)(int,bool){
		lo,hi:=0,len(files)
		if len(fence)>0{
			p,ok:=ma2857Bucket(k.t,k.id)
			if !ok {return 0,false}
			lo,hi=int(fence[p]),int(fence[p+1])
		}
		if hi-lo<=8{
			for i:=hi-1;i>=lo;i--{
				f:=files[i]
				if f.t==k.t && strings.TrimSuffix(f.name,packFileSuffix)==k.id{return i,true}
			}
			return 0,false
		}
		i:=lo+sort.Search(hi-lo,func(j int)bool{
			f:=files[lo+j]
			return f.t>k.t || (f.t==k.t&&strings.TrimSuffix(f.name,packFileSuffix)>k.id)
		})-1
		return i,i>=lo && files[i].t==k.t && strings.TrimSuffix(files[i].name,packFileSuffix)==k.id
	}
}

'''
Path(sys.argv[2]).write_text(s[:b]+new+v+s[b:])
