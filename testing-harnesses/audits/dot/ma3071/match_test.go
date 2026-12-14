package bench

import (
    "bytes"
    "fmt"
    "math/rand/v2"
    "strings"
    "testing"
)

func nativeBytes(a []byte,b string) int { return bytes.Compare(a,[]byte(b)) }
func nativeString(a []byte,b string) int { return strings.Compare(string(a),b) }
func hybrid(a []byte,b string) int {
    if min(len(a),len(b))<16 {return nsCmpBS(a,b)}
    return nativeBytes(a,b)
}
func stockControl(a []byte,b string) int { return nsCmpBS(a,b) }
var arms=[]struct{name string;call func([]byte,string)int}{
    {"stock",nsCmpBS},{"stockControl",stockControl},{"bytes",nativeBytes},{"string",nativeString},{"hybrid",hybrid},
}
type pair struct {a []byte;b string}
func TestMA3071Exact(t *testing.T){
    words:=[]string{""}
    alpha:=[]byte{0,1,'/',0x7f,0x80,0xff}
    start:=0
    for range 3{
        end:=len(words)
        for _,w:=range words[start:end] {for _,c:=range alpha{words=append(words,w+string([]byte{c}))}}
        start=end
    }
    n:=0
    compare:=func(a []byte,b string){
        want:=nsCmpBS(a,b)
        for _,p:=range arms[1:] {if got:=p.call(a,b);got!=want {t.Fatalf("%s %x %x: %d != %d",p.name,a,b,got,want)}}
        n++
    }
    for _,w:=range words{a:=[]byte(w);for _,v:=range words {compare(a,v)}}
    r:=rand.New(rand.NewPCG(3071,9))
    for j:=0;j<65536;j++{
        n1:=r.IntN(1025);n2:=r.IntN(1025)
        a,b:=make([]byte,n1),make([]byte,n2)
        for i:=range a {a[i]=byte(r.Uint64())};for i:=range b{b[i]=byte(r.Uint64())}
        copy(b[:min(n1,n2)/2],a)
        if j%4==0 {copy(b,a)}
        if j%7==0 {b=a}
        compare(a,string(b))
    }
    t.Logf("MA3071 exact comparator pairs=%d",n)
}

func benchPairs(shape string) []pair {
    r:=rand.New(rand.NewPCG(3071,11))
    p:=make([]pair,1024)
    for i:=range p {
        stem:=fmt.Sprintf("bkt\x00project-%03d/release-%03d",i%20,i%4)
        leaf:=fmt.Sprintf("/%06d",r.IntN(65536))
        a,b:=stem+leaf,stem+leaf
        switch shape {
        case "tiny":a=leaf;b=fmt.Sprintf("/%06d",r.IntN(65536))
        case "early":b=string(byte(i%29+'A'))+a
        case "modest":b=stem+fmt.Sprintf("/%06d",r.IntN(65536))
        case "long":a=stem+strings.Repeat("/pkg-",90)+leaf;b=a[:len(a)-3]+fmt.Sprintf("%03d",r.IntN(999))
        case "equal":if i%16==0 {b=a+"/_"}
        }
        p[i]=pair{[]byte(a),b}
    }
    return p
}
var observed int
func BenchmarkMA3071(b *testing.B){
    for _,s:=range []string{"tiny","early","modest","long","equal"} {
        p:=benchPairs(s)
        for _,arm:=range arms {b.Run(s+"/"+arm.name,func(b *testing.B){
            b.ReportAllocs()
            acc:=0
            for i:=0;b.Loop();i++ {x:=p[i&1023];acc+=arm.call(x.a,x.b)}
            observed=acc
        })}
    }
}
