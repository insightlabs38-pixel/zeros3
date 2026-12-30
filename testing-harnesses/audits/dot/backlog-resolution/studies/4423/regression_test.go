package main
import("bytes";"compress/zlib";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"hash/crc32";"io";"os";"path/filepath";"testing")
func TestBacklogNativePNGDeflateRecipe4423(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var p struct{Rows []struct{File,SourceSHA,WireSHA,FilteredSHA,IDATSHA string;WireOffset,WireBytes,FilteredBytes,IDATBytes int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4418/out/result.json");must(e);must(json.Unmarshal(b,&p))
 n:=0;var pngBytes,compressedBytes,filteredBytes,recipeBytes int64;var all bytes.Buffer
 for _,q:=range p.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4407_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};png:=b[q.WireOffset:q.WireOffset+q.WireBytes];if sha256.Sum256(png)!=id(q.WireSHA){t.Fatal("PNG")}
  var idat []byte;type span struct{off,end int;dataN int};var spans []span
  for at:=8;at<len(png);{k:=int(binary.BigEndian.Uint32(png[at:]));end:=at+12+k;if string(png[at+4:at+8])=="IDAT"{idat=append(idat,png[at+8:end-4]...);spans=append(spans,span{at,end,k})};at=end}
  if int64(len(idat))!=q.IDATBytes||sha256.Sum256(idat)!=id(q.IDATSHA){t.Fatal("zlib identity")}
  zr,e:=zlib.NewReader(bytes.NewReader(idat));must(e);filtered,e:=io.ReadAll(zr);must(e);must(zr.Close());if int64(len(filtered))!=q.FilteredBytes||sha256.Sum256(filtered)!=id(q.FilteredSHA){t.Fatal("filtered identity")}
  // The wrapper is only an adapter to the qualified exact raw DEFLATE IR;
  // retain the original zlib header and Adler trailer and PNG IDAT chunk cut.
  gzip:=append([]byte{0x1f,0x8b,8,0,0,0,0,0,0,255},idat[2:len(idat)-4]...);var tail [8]byte;binary.LittleEndian.PutUint32(tail[:4],crc32.ChecksumIEEE(filtered));binary.LittleEndian.PutUint32(tail[4:],uint32(len(filtered)));gzip=append(gzip,tail[:]...)
  h:=sha256.Sum256(filtered);decl:=CompositeByteSource{Kind:"raw",Path:"/known-filtered-source",Size:int64(len(filtered)),SHA:h};lim:=ExactGzipSourceLimits{WireBytes:16<<20,RecipeBytes:16<<20,SourceBytes:16<<20}
  recipe,e:=EncodeExactGzipSourceRecipe(ctx,bytes.NewReader(gzip),int64(len(gzip)),sha256.Sum256(gzip),decl,lim);must(e);var parsed ExactGzipSourceRecipe;must(json.Unmarshal(recipe,&parsed));v:=ExactGzipSourceView{source:bytes.NewReader(filtered),recipe:parsed};var dst bytes.Buffer;_,e=v.write(ctx,&dst);must(e);if !bytes.Equal(dst.Bytes(),gzip){t.Fatal("native exact raw deflate")}
  regenerated:=append(append(append([]byte{},idat[:2]...),dst.Bytes()[10:dst.Len()-8]...),idat[len(idat)-4:]...);if !bytes.Equal(regenerated,idat){t.Fatal("original zlib")}
  var reconstructed bytes.Buffer;cursor,k:=0,0
  for _,s:=range spans{reconstructed.Write(png[cursor:s.off+8]);data:=regenerated[k:k+s.dataN];reconstructed.Write(data);var crc [4]byte;h:=crc32.NewIEEE();h.Write([]byte("IDAT"));h.Write(data);binary.BigEndian.PutUint32(crc[:],h.Sum32());reconstructed.Write(crc[:]);cursor=s.end;k+=s.dataN}
  reconstructed.Write(png[cursor:]);if !bytes.Equal(reconstructed.Bytes(),png){t.Fatal("complete PNG exact")}
  n++;pngBytes+=int64(len(png));compressedBytes+=int64(len(idat));filteredBytes+=int64(len(filtered));recipeBytes+=int64(len(recipe));all.Write(recipe);t.Logf("actual PNG %s wire=%d filtered=%d exact native recipe=%d",q.File,len(png),len(filtered),len(recipe))
 }
 if n!=6||pngBytes!=191964{t.Fatal("actual coverage",n,pngBytes)}
 var packed bytes.Buffer;zw,e:=zlib.NewWriterLevel(&packed,3);must(e);_,e=zw.Write(all.Bytes());must(e);must(zw.Close())
 t.Logf("native exact PNG recipe reference=%d original PNG=%d original IDAT=%d source filtered=%d recipe JSON=%d recipe compressed=%d",n,pngBytes,compressedBytes,filteredBytes,recipeBytes,packed.Len())
}
