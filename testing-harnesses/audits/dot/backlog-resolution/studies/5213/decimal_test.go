package main
import("encoding/hex";"testing")
func TestDecimal5213(t *testing.T){
 for _,c:=range []struct{input,want string;p int;valid bool}{
  {"00000000","00",9,true},{"ffffffff","ff",9,true},{"00000000000004d2","04d2",18,true},{"fffffb2e","fb2e",9,true},{"000080","0080",9,true},{"ffff7f","ff7f",9,true},{"00007f","7f",9,true},{"ff80","80",9,true},{"7f","",1,false},{"","",9,false},{"000000000000000000000000000000000001","01",9,true},
 }{b,_:=hex.DecodeString(c.input);v,ok:=iceV3Decimal5213(b,c.p);if ok!=c.valid||ok&&hex.EncodeToString(v)!=c.want{t.Fatal(c,v,ok)}}
}
