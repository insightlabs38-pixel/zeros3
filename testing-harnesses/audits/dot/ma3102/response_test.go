package main

import (
    "bytes"
    "encoding/xml"
    "fmt"
    "net/http"
    "strings"
    "testing"
)

func ma3102Expected(t *testing.T,r deleteResultXML) string {
    t.Helper()
    b,e:=xml.Marshal(r)
    if e!=nil{t.Fatal(e)}
    return xml.Header+string(b)
}

func TestMA3102XML(t *testing.T){
    n:=0
    for _,stem:=range []string{"a", "日本語<>&/", "tab\t\r", string([]byte{0,0xff})}{
        for _,rows:=range []int{0,1,31,32,33,1000}{
            var r deleteResultXML
            for i:=0;i<rows;i++{
                key:=fmt.Sprintf("%s/%05d",stem,i)
                if i%3==0{r.Errors=append(r.Errors,deleteErrorXML{Key:key,Code:"InvalidArgument",Message:stem})
                }else{r.Deleted=append(r.Deleted,deletedXML{Key:key})}
            }
            want:=ma3102Expected(t,r)
            for _,prefix:=range []string{"","private previous bytes:"}{
                b:=make([]byte,len(prefix),512)
                copy(b,prefix)
                if got:=r.appendXML(b);string(got)!=prefix+want{t.Fatalf("renderer differs at %d rows",rows)}
                n++
            }
        }
    }
    t.Logf("MA3102 exact XML oracle and prefix=%d",n)
}

func TestMA3102Signed(t *testing.T){
    s,ts,sign:=z209Server(t,"us-east-1")
    if e:=s.CreateBucket("bkt");e!=nil{t.Fatal(e)}
    exact:=0
    for _,stem:=range []string{"ordinary/path/",strings.Repeat("long/file/",74),strings.Repeat("&<>",180)}{
        for _,n:=range []int{1,31,32,33,300,1000}{
            for _,quiet:=range []bool{false,true}{
                for _,mixed:=range []bool{false,true}{
                    var b bytes.Buffer
                    var r deleteResultXML
                    b.WriteString("<Delete>")
                    if quiet{b.WriteString("<Quiet>true</Quiet>")}
                    for i:=0;i<n;i++{
                        key:=fmt.Sprintf("%s%05d",stem,i)
                        b.WriteString("<Object><Key>")
                        if e:=xml.EscapeText(&b,[]byte(key));e!=nil{t.Fatal(e)}
                        b.WriteString("</Key>")
                        if mixed&&i%2==0{
                            b.WriteString("<VersionId>unsupported-version</VersionId>")
                            r.Errors=append(r.Errors,deleteErrorXML{Key:key,Code:"InvalidArgument",Message:"ZeroS3 does not support deleting specific object versions"})
                        }else if !quiet{r.Deleted=append(r.Deleted,deletedXML{Key:key})}
                        b.WriteString("</Object>")
                    }
                    b.WriteString("</Delete>")
                    code,got:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",b.Bytes())
                    if code!=200||got!=ma3102Expected(t,r){t.Fatalf("wire differs n=%d quiet=%t mixed=%t code=%d",n,quiet,mixed,code)}
                    exact++
                }
            }
        }
    }
    t.Logf("MA3102 exact signed XML=%d",exact)
}
