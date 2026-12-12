from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2393','MA2397').replace('ma2393','ma2397').replace('AnchorStaging','CleanAnchorStaging')
s=s.replace('"runtime"','"fmt"').replace('"time"','')
i=s.index('   var ref []uint64')
j=s.index(' })}',i)
s=s[:i]+'''   var ref []uint64
   var refReads int64
   want:=map[string]struct{ anchors int64; checksum string }{
      "nginx":{159859,"bff185a30daf6be2c4cdba748115b9ee82c5c5fc8a7e294c860bb7545b5738e0"},
      "zstd":{152356,"54db52386ba90acd94afedfc55ccf4c90c3106b266ed4bb9c191a0659d124031"},
      "generated":{262170,"5d18444b62ef36659b7172405fb650e022c3a34bd5aa59fc645123d3337342d1"},
      "wide-fallback":{1048230,"a2b8ac51499ea57126317af6014b861ed3554699e8a00c8e176f31eb041d3117"},
   }[c.name]
   var base io.ReaderAt=dwDcore_mem(c.b)
   if c.stream {base=ma2397Reader{bytes.NewReader(c.b)}}
   for _,workers:=range []int{1,2,4} {
      p.Workers=workers
      idx,err:=dwDcoreBuildWIndex(base,n,p.Anchor,p.Workers,&sha);mustOK(t,err)
      if gotPacked:=idx.tshift>=44;gotPacked==c.dense{t.Fatal("wrong cap split",gotPacked)}
      if workers==1{ref=slices.Clone(idx.table);refReads=idx.BuildReads}
      if !slices.Equal(ref,idx.table)||refReads!=idx.BuildReads||idx.Anchors!=want.anchors||idx.SHA!=sha{t.Fatal("table/stat changed across scanner counts")}
      var encoded bytes.Buffer
      _,err=dwDcoreWEncode(&encoded,dwDcore_mem(target),n,base,n,idx,p);mustOK(t,err)
      restored,_,err:=df30Decode(encoded.Bytes(),c.b,p);mustOK(t,err)
      if !bytes.Equal(restored,target){t.Fatal("decoded target differs")}
      encSHA:=sha256.Sum256(encoded.Bytes())
      if fmt.Sprintf("%x",encSHA)!=want.checksum{t.Fatal("envelope diverged from stock",encSHA,want.checksum)}
      t.Logf("MA2397 exact workers=%d table=%d anchors=%d container=%x target=%x bytes=%d",workers,len(idx.table),idx.Anchors,encSHA,expectedTarget,encoded.Len())
   }
'''+s[j:]
assert 'ma2397Packed' not in s
Path(sys.argv[2]).write_text(s)
