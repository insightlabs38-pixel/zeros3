package main
import("encoding/binary";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestReFSMinistorePayload4685(t *testing.T){
 type head struct{Start,End,Unused,OffsetStart,Count,OffsetEnd uint32;Level,Flags byte;SHA string}
 type rec struct{Size uint32;KeyOffset,KeyBytes,Flags,ValueOffset,ValueBytes uint16;Overlap int;SHA,KeySHA,ValueSHA string}
 var m struct{Rows []struct{File,SHA,HeaderDataSHA string;Version int;HeaderOffset uint32;Header head;Record rec;Records []struct{RawOffset,Offset uint32;Record rec}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4684/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 gotHeader:=func(v ReFSNodeHeaderReceipt,q head){if v.Start!=q.Start||v.End!=q.End||v.Unused!=q.Unused||v.OffsetStart!=q.OffsetStart||v.Count!=q.Count||v.OffsetEnd!=q.OffsetEnd||v.Level!=q.Level||v.Flags!=q.Flags||v.SHA!=id(q.SHA){t.Fatal("header receipt")}}
 gotRecord:=func(v ReFSNodeRecordReceipt,q rec){if v.Size!=q.Size||v.KeyOffset!=q.KeyOffset||v.KeyBytes!=q.KeyBytes||v.Flags!=q.Flags||v.ValueOffset!=q.ValueOffset||v.ValueBytes!=q.ValueBytes||v.Overlap!=q.Overlap||v.SHA!=id(q.SHA)||v.KeySHA!=id(q.KeySHA)||v.ValueSHA!=id(q.ValueSHA){t.Fatal("record receipt")}}
 total:=0;for _,q:=range m.Rows{b,e:=os.ReadFile(filepath.Join("/tmp/zs-resume/studies/4684/fixtures",q.File));if e!=nil{t.Fatal(e)};if q.Record.SHA!=""{v,e:=ParseReFSNodeRecord(b);if e!=nil{t.Fatal(e)};gotRecord(v,q.Record);if v.Overlap!=16{t.Fatal("actual upstream key-value prefix overlap")};continue};if q.Version==0{v,e:=ParseReFSNodeHeader(b);if e!=nil{t.Fatal(e)};gotHeader(v,q.Header);continue}
 v,e:=ParseReFSMinistorePayload(b,q.Version,4096,100);if e!=nil||v.SHA!=id(q.SHA)||v.HeaderOffset!=q.HeaderOffset||v.HeaderDataSHA!=id(q.HeaderDataSHA)||len(v.Records)!=len(q.Records){t.Fatal(q.File,e)};gotHeader(v.Header,q.Header);for i,r:=range q.Records{a:=v.Records[i];if a.RawOffset!=r.RawOffset||a.Offset!=r.Offset{t.Fatal("raw v3 offset")};gotRecord(a.Record,r.Record);total++}
 if p,e:=ParseReFSMinistorePayload(b,q.Version,4096,1);e==nil||p!=nil{t.Fatal("record budget")};changed:=append([]byte(nil),b...);at:=int(v.HeaderOffset+v.Header.OffsetStart);binary.LittleEndian.PutUint32(changed[at+4:],binary.LittleEndian.Uint32(changed[at:]));if p,e:=ParseReFSMinistorePayload(changed,q.Version,4096,100);e==nil||p!=nil{t.Fatal("overlapping record table")}
 };t.Logf("upstream ministore block controls=%d exact nested records=%d, v3 offset high bits retained, standalone key/value prefix overlap",len(m.Rows),total)
}
