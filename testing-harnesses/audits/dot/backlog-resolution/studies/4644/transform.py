import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a[:90]
 s=s.replace(a,b)
# Converter initializes metadata_uuid to the identical filesystem UUID. Accept only zero or exact FSID; no alternate metadata UUID.
replace('!bytes.Equal(s[571:587],make([]byte,16))','(!bytes.Equal(s[571:587],make([]byte,16))&&!bytes.Equal(s[571:587],s[32:48]))')
replace('u16(z[196:])!=typ||!btrfsPhysicalCheck(z,typ)','u16(z[196:])!=typ||(!bytes.Equal(z[571:587],make([]byte,16))&&!bytes.Equal(z[571:587],d.FSID[:]))||!btrfsPhysicalCheck(z,typ)')
replace('if run.kind==1&&run.disk==0{continue};if run.ram>', '''if run.kind==1&&run.disk==0{continue}
 if run.kind==1&&run.codec==0{lo,hi:=max(offset,run.start),min(end,run.start+run.length);from,count:=run.offset+lo-run.start,hi-lo;if from>run.stored||count>run.stored-from{return fail(fmt.Errorf("Btrfs data: raw range coverage"))};first:=from/sector*sector;last:=from+count;if rem:=last%sector;rem!=0{if sector-rem>run.stored-last{return fail(fmt.Errorf("Btrfs data: raw padding coverage"))};last+=sector-rem};raw,e:=v.readVerifiedSectors(a,run.disk+first,last-first);rec.PhysicalBytes=a.read;if e!=nil{return fail(e)};copy(out[lo-offset:hi-offset],raw[from-first:from-first+count]);continue}
 if run.ram>''')
a='''if run.stored>uint64(math.MaxInt){return fail(fmt.Errorf("Btrfs data: stored budget"))};copies,e:=BtrfsPhysicalMap(d,run.disk,run.stored);if e!=nil{return fail(e)};for j,p:=range copies{z,e:=a.at(int64(p),int64(run.stored));rec.PhysicalBytes=a.read;if e!=nil{return fail(e)};if j==0{raw=z}else if !bytes.Equal(raw,z){return fail(fmt.Errorf("Btrfs data: mirror mismatch"))}}
 for j:=uint64(0);j<run.stored;j+=sector{sum,ok:=v.sums[run.disk+j];if !ok{return fail(fmt.Errorf("Btrfs data: missing sector checksum"))};part:=raw[j:j+sector];if d.ChecksumType==0{if len(sum)!=4||binary.LittleEndian.Uint32(sum)!=crc32.Checksum(part,btrfsPhysicalCRC){return fail(fmt.Errorf("Btrfs data: sector checksum"))}}else{h:=sha256.Sum256(part);if !bytes.Equal(sum,h[:]){return fail(fmt.Errorf("Btrfs data: sector checksum"))}}}'''
replace(a,'''var e error;raw,e=v.readVerifiedSectors(a,run.disk,run.stored);rec.PhysicalBytes=a.read;if e!=nil{return fail(e)}''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';p.write_text(s)
