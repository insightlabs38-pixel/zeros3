package main

import (
    "bytes"
    "encoding/binary"
    "testing"
)

func TestMA3934PrefixGolden(t *testing.T){
    // Include empty input, shrinking keys, same key, mismatch at every
    // byte around word boundaries, and non-ASCII bytes. Compare all
    // resulting row bytes against the original scalar encoding, not
    // just against an implementation using the same prefix helper.
    for _,n:=range []int{0,1,7,8,9,15,16,17,63,64,65,1024,3500}{
        for _, cut:=range []int{0,1,7,8,9,15,16,n/2,n}{
            if cut>n{continue}
            a:=bytes.Repeat([]byte{0x81},n)
            b:=bytes.Clone(a)
            if cut<n{b[cut]=0xe9}
            keys:=[][]byte{nil,a,b,b[:cut],b,nil}
            var p metadataPageRows
            var prev, want []byte
            keyBytes:=0
            for _,k:=range keys{
                val:=append([]byte{0xa7},k[:min(8,len(k))]...)
                p.append(k,val)
                shared:=0
                for shared<min(len(prev),len(k))&&prev[shared]==k[shared]{shared++}
                want=binary.AppendUvarint(want,uint64(shared))
                want=binary.AppendUvarint(want,uint64(len(k)-shared))
                want=binary.AppendUvarint(want,uint64(len(val)))
                want=append(want,k[shared:]...)
                want=append(want,val...)
                prev=k
                keyBytes+=len(k)
            }
            if !bytes.Equal(p.body,want)||!bytes.Equal(p.last,prev)||len(p.first)!=0||p.rowCount!=len(keys)||p.keyBytes!=keyBytes{t.Fatalf("row and state differ length %d cut %d",n,cut)}
        }
    }
    t.Log("MA3934 exact: scalar bytes and row state")
}
