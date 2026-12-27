package main
import(
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "hash/crc32"
 "io"
 "math"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
func openAuthSimilarityObserved2320(src io.ReaderAt, size int64, emit func(authSimilarityEntry)) (*authSimilarityRun, error) {
	var header [authSimilarityRunHeader + 4]byte
	if size < int64(len(header)) {
		return nil, fmt.Errorf("%w: truncated header", errAuthSimilarityRun)
	}
	if _, err := src.ReadAt(header[:], 0); err != nil {
		return nil, err
	}
	prefix := 16
	switch string(header[:4]) {
	case authSimilarityRunMagic:
	case authSimilarityCompactMagic:
		prefix = int(header[20])
		if prefix != 0 && prefix != 8 && prefix != 12 || !allZero(header[21:]) {
			return nil, fmt.Errorf("%w: unsupported prefix or reserved bytes", errAuthSimilarityRun)
		}
	default:
		return nil, fmt.Errorf("%w: unsupported format", errAuthSimilarityRun)
	}
	layout := authSimilarityGeometry(prefix)
	gen, count := binary.LittleEndian.Uint64(header[4:]), binary.LittleEndian.Uint64(header[12:])
	if gen == 0 || count > math.MaxUint32 || size != layout.base+int64(count)*int64(layout.entry)+4 {
		return nil, fmt.Errorf("%w: generation, count, or file size", errAuthSimilarityRun)
	}
	directory := make([]byte, int(layout.base)-layout.header)
	if _, err := src.ReadAt(directory, int64(layout.header)); err != nil {
		return nil, err
	}
	r := &authSimilarityRun{authSimilarityLayout: layout, src: src, size: size,
		generation: gen, count: uint32(count), directory: make([]uint32, len(directory)/4)}
	var prev uint32
	for i := range r.directory {
		off := binary.LittleEndian.Uint32(directory[i*4:])
		if off < prev || off > r.count || i == 0 && off != 0 {
			return nil, fmt.Errorf("%w: bucket directory at %d", errAuthSimilarityRun, i)
		}
		r.directory[i], prev = off, off
	}
	if prev != r.count {
		return nil, fmt.Errorf("%w: bucket directory end", errAuthSimilarityRun)
	}

	crc, sha := crc32.New(castagnoliTable), sha256.New()
	verified := io.MultiWriter(crc, sha)
	verified.Write(header[:layout.header])
	verified.Write(directory)
	body := io.NewSectionReader(src, layout.base, size-layout.base-4)
	reader := bufio.NewReaderSize(io.TeeReader(body, verified), 64<<10)
	var raw [authSimilarityMaxEntry]byte
	for bucket := 0; bucket+1 < len(r.directory); bucket++ {
		start, end := r.directory[bucket], r.directory[bucket+1]
		var lastFeature uint64
		var lastID uint32
		for i := start; i < end; i++ {
			if _, err := io.ReadFull(reader, raw[:r.entry]); err != nil {
				return nil, err
			}
			feature, id, valid := r.posting(raw[:r.entry])
			if !valid || id == 0 || i > start && (feature < lastFeature || feature == lastFeature && id <= lastID) {
				return nil, fmt.Errorf("%w: posting order, feature or ID at %d", errAuthSimilarityRun, i)
			}
			lastFeature, lastID = feature, id
			r.highestID = max(r.highestID, id)
			emit(authSimilarityEntry{feature:feature|uint64(bucket)<<(64-r.prefix),id:id})
		}
	}
	var trailer [4]byte
	if _, err := src.ReadAt(trailer[:], size-4); err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint32(trailer[:]) != crc.Sum32() {
		return nil, fmt.Errorf("%w: checksum", errAuthSimilarityRun)
	}
	sha.Write(trailer[:])
	sha.Sum(r.digest[:0])
	return r, nil
}
type countRead2320 struct{r io.ReaderAt;calls,bytes int64}
func(c *countRead2320)ReadAt(p []byte,off int64)(int,error){n,e:=c.r.ReadAt(p,off);c.calls++;c.bytes+=int64(n);return n,e}
func TestBacklogVerifiedReadCounters2320(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"))
 for _,rows:=range []int{512,2048}{
  stage:=t.TempDir();var descs []authSimilarityStageRun;var actualRows int;var sourceBytes int64
  for g:=0;g<8;g++{
   var entries []authSimilarityEntry
   for k:=0;k<rows/8;k++{
    id:=g*(rows/8)+k+1
    start:=id*97313%(len(raw)-(32<<10));p:=append(bytes.Clone(raw[start:start+(32<<10)]),[]byte(fmt.Sprintf("actual source %d",id))...)
    key:=fmt.Sprintf("source-%d-%d",rows,id);_,e=s.PutObject("source",key,p,"application/octet-stream",nil);must(e)
    _,read,e:=s.GetObject("source",key);must(e);if !bytes.Equal(p,read){t.Fatal("actual source read")}
    f,e:=authSketchAt(bytes.NewReader(read),int64(len(read)),16);must(e);slices.Sort(f);f=slices.Compact(f)
    for _,v:=range f{entries=append(entries,authSimilarityEntry{feature:v,id:uint32(id)})}
    sourceBytes+=int64(len(p))
   }
   actualRows+=len(entries);d,e:=writeAuthSimilarityStageRun(stage,227,entries);must(e);descs=append(descs,d)
  }
  var canonical []authSimilarityEntry
  for _,d:=range descs{canonical,e=appendAuthSimilarityRunEntries(filepath.Join(stage,d.Name),227,d,canonical);must(e)}
  var stockOut bytes.Buffer;must(writeAuthSimilarityRun(&stockOut,227,canonical))
  wantSHA:=sha256.Sum256(stockOut.Bytes())
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{
   arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now()
   var calls,readBytes int64;var all []authSimilarityEntry
   for _,d:=range descs{
    f,e:=os.Open(filepath.Join(stage,d.Name));must(e);st,e:=f.Stat();must(e);meter:=&countRead2320{r:f}
    var r *authSimilarityRun
    if arm==0{
     r,e=openAuthSimilarityRun(meter,st.Size());must(e)
     read:=bufio.NewReaderSize(io.NewSectionReader(meter,r.base,int64(r.count)*int64(r.entry)),64<<10);var b [authSimilarityMaxEntry]byte
     for bucket:=0;bucket+1<len(r.directory);bucket++{for i:=r.directory[bucket];i<r.directory[bucket+1];i++{_,e=io.ReadFull(read,b[:r.entry]);must(e);feature,id,ok:=r.posting(b[:r.entry]);if !ok{t.Fatal("posting")};all=append(all,authSimilarityEntry{feature:feature|uint64(bucket)<<(64-r.prefix),id:id})}}
    }else{
     r,e=openAuthSimilarityObserved2320(meter,st.Size(),func(x authSimilarityEntry){all=append(all,x)});must(e)
    }
    if r.generation!=227||r.count!=d.Postings||fmt.Sprintf("%x",r.digest)!=d.SHA256{t.Fatal("full source descriptor")}
    calls+=meter.calls;readBytes+=meter.bytes;must(f.Close())
   }
   var out bytes.Buffer;must(writeAuthSimilarityRun(&out,227,all));if sha256.Sum256(out.Bytes())!=wantSHA||!bytes.Equal(out.Bytes(),stockOut.Bytes()){t.Fatal("exact destination bytes")}
   vr,e:=openAuthSimilarityRun(bytes.NewReader(out.Bytes()),int64(out.Len()));must(e);if vr.count!=uint32(actualRows){t.Fatal("exact merged count")}
   wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("actual_objects=%d source_bytes=%d postings=%d arm=%d rep=%d actual_readat_requests=%d actual_input_bytes=%d alloc=%d output=%d wall=%s",rows,sourceBytes,actualRows,arm,rep,calls,readBytes,after.TotalAlloc-before.TotalAlloc,out.Len(),wall)
  }}
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
