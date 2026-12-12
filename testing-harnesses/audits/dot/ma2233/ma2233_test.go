//go:build linux

package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "slices"
 "encoding/hex"
 "encoding/binary"
 "os"
 "runtime"
 "testing"
 "time"
)

type ma2233ReaderAt struct{f *os.File; calls, n int64}
func (x *ma2233ReaderAt) ReadAt(p []byte, at int64)(int,error){
 n,e:=x.f.ReadAt(p,at);x.calls++;x.n+=int64(n);return n,e
}

func TestMA2233LocalReadIndexBuildExact(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"raw","blocked","native"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   switch lane{
   case "raw":dir,_=df22Store(t,12,1_100_000)
   case "blocked":
    dir=t.TempDir()
    st,e:=OpenStore(dir);mustOK(t,e)
    old:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=old}()
    b5PutAll(t,st,map[string][]byte{"a":b5Text(31,3<<20),"b":b5Text(32,2<<20)})
    mustOK(t,st.Close())
    b5Repack(t,dir,repackOptions{BlockLog:14})
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   case "native":
    dir,_=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   st,e:=OpenStore(dir);mustOK(t,e);defer st.Close()
   type sample struct{f *os.File;size int64;id string;want [3][]byte}
   var all []sample
   var records,tables,dicts int
   offsets:=[3]int64{0,113,33481}
   for _,p:=range st.packSnap().packs{
    if p.open||p.tier!=tierCold{continue}
    f,e:=os.Open(p.path);mustOK(t,e);defer f.Close()
    x:=sample{f:f,size:p.size,id:p.id}
    for i,off:=range offsets{
     x.want[i],e=ma2233StockReadIndex(f,p.size,p.id,off);mustOK(t,e)
    }
    if len(x.want[0])==0{continue}
    idx,e:=parseRemoteReadIndex(x.want[0]);mustOK(t,e)
    for _,p:=range idx.entries{
     switch p.kind{case remoteReadRaw:records++
     case remoteReadTable:tables++
     case remoteReadRecord:dicts++}
    }
    all=append(all,x)
   }
   if len(all)==0||lane=="raw"&&records==0||lane!="raw"&&tables==0{t.Fatal("nontrivial actual indexed codecs",lane,len(all),records,tables,dicts)}
   t.Logf("MA2233 lane=%s packs=%d raw=%d blocked=%d dict=%d",lane,len(all),records,tables,dicts)
   for rep:=range 3{
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     now:=time.Now();var calls,n int64
     for _,p:=range all{
      for i,off:=range offsets{
       r:=&ma2233ReaderAt{f:p.f}
       got,e:=buildRemoteReadIndex(r,p.size,p.id,off);mustOK(t,e)
       if !bytes.Equal(got,p.want[i]){t.Fatal("exact index bytes changed",lane,i)}
       calls+=r.calls;n+=r.n
      }
     }
     wall:=time.Since(now);runtime.ReadMemStats(&b)
     t.Logf("MA2233 row lane=%s rep=%d compared=%d reads=%d bytes=%d alloc=%d wall=%d",lane,rep,len(all)*3,calls,n,b.TotalAlloc-a.TotalAlloc,wall.Nanoseconds())
   }
  })
 }
 t.Run("dictionary-free",func(t *testing.T){
  dir:=t.TempDir()
  s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
  comp:=newPackCompressor()
  comp.blockLog=14
  b,e:=s.newPackBuilder(tierCold,comp,8);mustOK(t,e)
  for i:=range 8{
   data:=b5Text(uint64(2230+i),160<<10)
   b.Add(sha256.Sum256(data),data)
  }
  path,records,e:=b.Finish();mustOK(t,e)
  f,e:=os.Open(path);mustOK(t,e);defer f.Close()
  st,e:=f.Stat();mustOK(t,e)
  for _,off:=range []int64{0,113,33481}{
   blob,e:=buildRemoteReadIndex(f,st.Size(),hex.EncodeToString(b.sum[:]),off);mustOK(t,e)
   want,e:=ma2233StockReadIndex(f,st.Size(),hex.EncodeToString(b.sum[:]),off);mustOK(t,e)
   if !bytes.Equal(blob,want){t.Fatal("dictionary-free stock index changed")}
   ix,e:=parseRemoteReadIndex(blob);mustOK(t,e)
   if len(records)!=8||len(ix.entries)!=len(records){t.Fatal("expected dictionary-free blocked entries",len(records),len(ix.entries))}
   for i,r:=range records {
    if r.codec!=packCodecBlocked{t.Fatal("not a dictionary-free blocked record",r.codec)}
    var hdr [packBlockHeader]byte
    _,e=f.ReadAt(hdr[:],int64(r.off));mustOK(t,e)
    if [32]byte(hdr[4:36])!=([32]byte{}){t.Fatal("dictionary use was not disabled by the fixture")}
    n:=int(binary.LittleEndian.Uint16(hdr[2:4]))
    fromPack:=make([]byte,packBlockHeader+n*packBlockEntry)
    _,e=f.ReadAt(fromPack,int64(r.off));mustOK(t,e)
    e0:=ix.entries[i]
    if e0.kind!=remoteReadTable||e0.off!=r.off||!bytes.Equal(e0.data,fromPack){t.Fatal("exact dictionary-free table changed",i)}
   }
  }
  t.Log("MA2233 dictionary_free records=8 alignments=3 exact_table_checks=24")
 })
}

// Stock reference from pinned DF81 for byte-by-byte qualification.
func ma2233StockReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {
	entries, bodySHA, err := readPackLayout(f, size)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, size-packFooterSize)); err != nil {
		return nil, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != hex.EncodeToString(bodySHA[:]) || got != id {
		return nil, fmt.Errorf("remote: pack %s does not hash to its id; nothing was published", id)
	}
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1) // pack offsets on the object's page grid
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	// Readers look a dictionary up in the index only by the digest block headers
	// cite; the second copy is reached through the pack itself (DF33: with larger
	// dictionaries, indexing it too doubled their local cost).
	cited := map[[32]byte]bool{}
	for _, e := range entries {
		if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			cited[[32]byte(bh[4:36])] = true
		}
	}
	var data, buf []byte
	count := 0
	for _, e := range entries {
		var kind byte
		start := len(data)
		switch {
		case e.codec == packCodecRaw && e.logical > bs:
			buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}
			if sha256.Sum256(buf) != e.sha {
				return nil, fmt.Errorf("remote: pack %s record %x is corrupt", id, e.sha[:6])
			}
			g1, n := rawGrid(int64(e.off), int64(e.logical), align, rawLog)
			for k := range n {
				lo, hi := int64(0), g1-int64(e.off)
				if k > 0 {
					lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
				}
				sum := sha256.Sum256(buf[lo:min(int64(e.logical), hi)])
				data = append(data, sum[:]...)
			}
			kind = remoteReadRaw
		case isBlockedCodec(e.codec):
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {
				return nil, err
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			data = append(data, tbl...)
			kind = remoteReadTable
		case (e.codec == packCodecDict || e.codec == packCodecNativeDict) && cited[e.sha]:
			rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)
			kind = remoteReadRecord
		default:
			continue
		}
		head = binary.LittleEndian.AppendUint64(head, e.off)
		head = append(head, kind, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		count++
	}
	if count == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(count))
	return append(head, data...), nil
}

