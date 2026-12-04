import pathlib, re, subprocess, sys
s=subprocess.check_output(['git','show','HEAD:zeros3.go']).decode()
match=re.search(r'^func cdcScan\(.*?\n}\n',s,re.M|re.S)
assert match
old=match.group()
if sys.argv[1]=='paired':
 start='''var lr1ShiftedGear = func() (out [256]uint64) {
	for i,v := range gearTable { out[i] = v << 1 }
	return out
}()

func cdcScan(d []byte, i, end int, hash uint64, mask uint64) (int, uint64) {
	wideMask := mask << 1
	for ; i+2 <= end; i+=2 {
		b := d[i:i+2:i+2]
		p := (hash << 2) + lr1ShiftedGear[b[0]]
		if p & wideMask == 0 { return i,(hash << 1) + gearTable[b[0]] }
		hash = p + gearTable[b[1]]
		if hash & mask == 0 { return i+1,hash }
	}
'''
 new=start+old[old.index('\tfor ; i < end; i++ {'):]
elif sys.argv[1]=='grouped':
 scan='''		if (((h0&mask)-1)|((h1&mask)-1)|((h2&mask)-1)|((h3&mask)-1))>>63 != 0 {
			if h0&mask == 0 { return i,h0 }
			if h1&mask == 0 { return i+1,h1 }
			if h2&mask == 0 { return i+2,h2 }
			return i+3,h3
		}
'''
 # Only CDC's low masks can use bit63 as a zero sentinel. Retain the
 # original loop for any future caller passing a high-bit mask.
 assert 'h0&mask == 0' in old
 new=old[:old.index('\t\tif h0&mask == 0 {')]+scan+old[old.index('\t\thash = h3'):]
 entry='''	if mask>>63 != 0 { return lr1WideMaskScan(d,i,end,hash,mask) }
'''
 new=new.replace('\n\tfor ; i+4', '\n'+entry+'\tfor ; i+4',1)
 new+='''
func lr1WideMaskScan(d []byte,i,end int,hash,mask uint64)(int,uint64){
	for ;i<end;i++{hash=(hash<<1)+gearTable[d[i]];if hash&mask==0{return i,hash}}
	return -(end+1),hash
}
'''
else: raise SystemExit("choose paired or grouped")
pathlib.Path('zeros3.go').write_text(s[:match.start()]+new+s[match.end():])
