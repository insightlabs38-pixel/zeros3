package main
import(
 "archive/tar"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "hash/crc32"
 "io"
 "os"
 "runtime"
 "testing"
 "time"
)
func hintedRepRoot2318(b []byte) (*repRoot, error) {
	if len(b) < len(repRootMagic)+1+4 || len(b) > repMaxRootSize {
		return nil, fmt.Errorf("%w: root length %d", errRepDescriptor, len(b))
	}
	body, tail := b[:len(b)-4], b[len(b)-4:]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(tail) {
		return nil, fmt.Errorf("%w: root checksum", errRepDescriptor)
	}
	if string(body[:4]) != repRootMagic {
		return nil, fmt.Errorf("%w: root magic", errRepDescriptor)
	}
	if body[4] != repRootVersion {
		return nil, fmt.Errorf("%w: root version %d", errRepUnsupported, body[4])
	}
	pos := 5
	ulen, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if ulen == 0 || ulen > repMaxUUIDLen || uint64(len(body)-pos) < ulen+32 {
		return nil, fmt.Errorf("%w: manifest identity", errRepDescriptor)
	}
	r := &repRoot{ManifestUUID: string(body[pos : pos+int(ulen)]), Descs: map[[32]byte]*repDesc{}}
	pos += int(ulen)
	copy(r.ObjSHA[:], body[pos:])
	pos += 32
	sz, n, err := repMinUvarint(body[pos:])
	if err != nil || sz > 1<<62 {
		return nil, fmt.Errorf("%w: object size", errRepDescriptor)
	}
	r.ObjSize = int64(sz)
	pos += n
	if len(body)-pos < 32 {
		return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
	}
	copy(r.Rep[:], body[pos:])
	pos += 32
	nd, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if nd > uint64(len(body)-pos)/36 {
		return nil, fmt.Errorf("%w: %d descriptors in %d bytes", errRepDescriptor, nd, len(body)-pos)
	}
	if nd > 8 {r.Descs=make(map[[32]byte]*repDesc,int(min(nd,1024)))}
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {
		if len(body)-pos < 32 {
			return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		var id [32]byte
		copy(id[:], body[pos:])
		pos += 32
		if i > 0 && bytes.Compare(id[:], prev[:]) <= 0 {
			return nil, fmt.Errorf("%w: descriptors not strictly ascending", errRepDescriptor)
		}
		prev = id
		d, used, err := parseRepDesc(body[pos:])
		if err != nil {
			return nil, err
		}
		pos += used
		r.Descs[id] = d
	}
	if pos != len(body) {
		return nil, fmt.Errorf("%w: %d trailing bytes", errRepDescriptor, len(body)-pos)
	}
	return r, nil
}
func TestBacklogActualRepRootMapHint2318(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 for _,members:=range []int{0,16,64,192}{
  t.Run(fmt.Sprint(members),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("archive"))
   var data []byte
   if members==0{data,e=os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz");must(e)}else{
    var buf bytes.Buffer;tw:=tar.NewWriter(&buf);size:=max(384<<10,repDirectMax+1024)
    for i:=0;i<members;i++{at:=i*97313%(len(raw)-size);p:=raw[at:at+size];must(tw.WriteHeader(&tar.Header{Name:fmt.Sprintf("source-%04d.go",i),Size:int64(len(p)),Mode:0644,Format:tar.FormatUSTAR}));_,e=tw.Write(p);must(e)}
    must(tw.Close());data=buf.Bytes()
   }
   en,e:=s.PutObject("archive","input",data,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e)
   root,floor,e:=s.repConstructAt(m,nil,nil,0,true);must(e)
   must(s.publishRepRootAt(root,floor))
   if members!=0&&len(root.Descs)<members/2{t.Fatal("actual virtual geometry too small",len(root.Descs))}
   frame,e:=root.marshal();must(e);p,e:=hintedRepRoot2318(frame);must(e);q,e:=p.marshal();must(e);if !bytes.Equal(frame,q){t.Fatal("exact canonical root bytes")}
   src:=s.newRepSource(p.Descs,nil);env:=&repEnv{Src:src,Limits:repProdLimits};n,h,e:=env.reconstruct(p.Rep,io.Discard);must(e);src.close();if n!=int64(len(data))||h!=sha256.Sum256(data){t.Fatal("exact native physical body")}
   for _,cut:=range []int{0,1,len(frame)/2,len(frame)-1}{a,ae:=unmarshalRepRoot(frame[:cut]);b,be:=hintedRepRoot2318(frame[:cut]);if (ae==nil)!=(be==nil)||a!=nil||b!=nil{t.Fatal("ordinary truncated control",cut)}}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();var last *repRoot
    for k:=0;k<128;k++{if arm==0{last,e=unmarshalRepRoot(frame)}else{last,e=hintedRepRoot2318(frame)};must(e);if last.ObjSHA!=root.ObjSHA||len(last.Descs)!=len(root.Descs){t.Fatal("exact root parse")}}
    wall:=time.Since(start);runtime.ReadMemStats(&after);runtime.KeepAlive(last);t.Logf("members=%d desc=%d wire=%d arm=%d rep=%d calls=128 alloc=%d wall=%s",members,len(root.Descs),len(frame),arm,rep,after.TotalAlloc-before.TotalAlloc,wall)
   }}
   v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  })
 }
}
