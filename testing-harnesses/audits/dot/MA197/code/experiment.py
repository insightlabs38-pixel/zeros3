from pathlib import Path
p=Path('work/zeros3.go');s=p.read_text();a=s.index('func (r *locRun) span(');b=s.index('\n// readRow',a)
f=s[a:b].replace('func (r *locRun)', 'var ma197Mode int // lab only\n\nfunc (r *locRun)',1)
f=f.replace('at, _ := slices.BinarySearch(r.fps[lo:end], fp)','''tags := r.fps[lo:end]
	at := 0
	switch {
	case ma197Mode == 1 && len(tags) <= 12:
		for at<len(tags)&&tags[at]<fp{at++}
	case ma197Mode == 2 && len(tags) <= 12:
		for _,t:=range tags{at+=int((uint32(t)-uint32(fp))>>31)}
	case ma197Mode == 3 && len(tags) <= 16:
		i:=0
		for ;i+4<=len(tags);i+=4 {
			v:=tags[i:i+4]
			at+=int((uint32(v[0])-uint32(fp))>>31)+int((uint32(v[1])-uint32(fp))>>31)
			at+=int((uint32(v[2])-uint32(fp))>>31)+int((uint32(v[3])-uint32(fp))>>31)
		}
		for ;i<len(tags);i++ {at+=int((uint32(tags[i])-uint32(fp))>>31)}
	default:
		at,_=slices.BinarySearch(tags,fp)
	}''')
assert f!=s[a:b];p.write_text(s[:a]+f+s[b:])
