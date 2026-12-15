package main
import(
 "bytes"
 "errors"
 "fmt"
 "io"
 "strings"
 "testing"
)
type ma3433ErrReads struct{
 *bytes.Reader
 wide,exact int
 bad int64
}
func(r *ma3433ErrReads)ReadAt(p []byte,o int64)(int,error){
 if len(p)>4{r.wide++;return 0,io.ErrUnexpectedEOF}
 r.exact++
 if o==r.bad{return 0,io.ErrUnexpectedEOF}
 return r.Reader.ReadAt(p,o)
}
func TestMA3433RedoPreflightBoundary(t *testing.T){
 units:=[]txnUnit{{off:0,frames:[]byte("aaaa")},{off:4,frames:[]byte("bbbb")},{off:8,frames:[]byte("cccc")},{off:12,frames:[]byte("dddd")}}
 for _,tc:=range []struct{label,body string;bad,size,sealed int64;first,exact,wide int;wantErr string}{
   {"intact", "aaaabbbbccccdddd",-1,16,0,-1,4,1,""},
   {"mismatch-precedes-read-error", "aaaaxxxxccccdddd",8,16,0,1,2,1,""},
   {"read-error-after-intact-start", "aaaabbbbccccdddd",8,16,0,-1,3,1,"EOF"},
   {"short-final-unit", "aaaabbbbccccddd",-1,15,0,3,3,1,""},
   {"sealed-first", "aaaabbbbccccdddd",-1,16,4,-1,3,1,""},
   {"crossed-seal", "aaaabbbbccccdddd",-1,16,5,-1,0,0,"crosses the sealed"},
 }{
   t.Run(tc.label,func(t *testing.T){
     r:=&ma3433ErrReads{Reader:bytes.NewReader([]byte(tc.body)),bad:tc.bad}
     first,err:=txnFirstMissingFrame(r,units,tc.size,tc.sealed)
     if first!=tc.first||r.exact!=tc.exact||r.wide!=tc.wide{t.Fatalf("first=%d exact=%d wide=%d err=%v",first,r.exact,r.wide,err)}
     if tc.wantErr==""&&err!=nil||tc.wantErr!=""&&(err==nil||!strings.Contains(err.Error(),tc.wantErr)){t.Fatalf("err %v want %q",err,tc.wantErr)}
     if tc.wantErr=="EOF"&&!errors.Is(err,io.ErrUnexpectedEOF){t.Fatal("underlying read cause lost")}
   })
 }
 // One skipped byte: comparisons on both intervals, no gap/padding read.
 r:=&ma3433ErrReads{Reader:bytes.NewReader([]byte("aaaaXbbbb")),bad:-1}
 if i,e:=txnFirstMissingFrame(r,[]txnUnit{{off:0,frames:[]byte("aaaa")},{off:5,frames:[]byte("bbbb")}},9,0);i!=-1||e!=nil||r.exact!=2||r.wide!=0{t.Fatal(fmt.Errorf("gap verification differs: %d %v %+v",i,e,r))}
 t.Log("MA3433 exact: first mismatch, no overread and one failed prefetch before original exact errors")
}
