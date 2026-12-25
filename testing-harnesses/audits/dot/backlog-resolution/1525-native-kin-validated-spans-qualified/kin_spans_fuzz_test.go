package main
import("bytes";"testing")
func FuzzKinSpans1525(f *testing.F){
 k:=kinSketch{lvl:9,fps:[]uint64{1<<20|9,77<<30|11}}
 f.Add(kinFrame([]byte(kinMagic),k.append(nil)));f.Add([]byte(kinMagic));f.Add([]byte{1,2,3})
 f.Fuzz(func(t *testing.T,b []byte){
  if len(b)>1<<20{return}
  for _,x:=range [][]byte{b,kinFrame([]byte(kinMagic),b)}{
   var stock,actual,spans,decodedA,decodedB []byte
   a:=kinEachStock1525(x,func(k kinSketch,raw []byte){stock=append(stock,raw...);decodedA=k.append(decodedA)})
   z:=kinEachSpans(x,func(k kinSketch,raw []byte){actual=append(actual,raw...);decodedB=k.append(decodedB)},func(raw []byte){spans=append(spans,raw...)})
   if a!=z||!bytes.Equal(stock,actual)||!bytes.Equal(actual,spans)||!bytes.Equal(decodedA,decodedB){t.Fatal("exact stock prefix/span/status mismatch")}
  }
 })
}
