func directOrder(a []byte,b string) int {
    if string(a)<b{return -1}
    if string(a)>b{return 1}
    return 0
}
func equalityFirst(a []byte,b string) int {
    if string(a)==b{return 0}
    return nsCmpBS(a,b)
}
func probeWord(a []byte,b string) int {
    n:=min(len(a),len(b))
    if n<8 {return nsCmpBS(a,b)}
    if a[0]!=b[0] {return cmp.Compare(a[0],b[0])}
    var word [8]byte
    i:=0
    for ;i+len(word)<=n;i+=len(word){
        copy(word[:],b[i:i+len(word)])
        x,y:=binary.BigEndian.Uint64(a[i:i+len(word)]),binary.BigEndian.Uint64(word[:])
        if x!=y{return cmp.Compare(x,y)}
    }
    return nsCmpBS(a[i:],b[i:])
}
func gatedWord(a []byte,b string) int {
    if min(len(a),len(b))<48 {return nsCmpBS(a,b)}
    return probeWord(a,b)
}
