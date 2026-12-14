package main

import (
    "bufio"
    "bytes"
    "encoding/binary"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "strconv"
    "strings"
    "testing"
)

func TestMA3325SigningFrameEdges(t *testing.T) {
    for _,n:=range []int{24,authImportBatchFrame-1,authImportBatchFrame,authImportBatchFrame+1,2*authImportBatchFrame+71} {
        t.Run(strconv.Itoa(n),func(t *testing.T){
            h:=binary.AppendUvarint([]byte(authImportBatchMagic),1)
            payload:=make([]byte,n-len(h)-8)
            for i:=range payload{payload[i]=byte(i^(i>>7))}
            want:=append(binary.BigEndian.AppendUint64(h,uint64(len(payload))),payload...)
            checked:=make(chan error,1)
            peer:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
                e:=ma3325ReadFraming(r,want)
                checked<-e
                if e!=nil{http.Error(w,e.Error(),http.StatusBadRequest);return}
                _=json.NewEncoder(w).Encode(authImportBatchResponse{Items:[]authImportBatchOutcome{{Status:200}}})
            }))
            defer peer.Close()
            cfg:=syncClientConfig{Endpoint:peer.URL,Creds:Credentials{AccessKeyID:defaultAccessKeyID,SecretAccessKey:defaultSecretAccessKey},Region:defaultRegion}
            reply,e:=postAuthorityImportBatch(cfg,[]*authPrepared{{body:payload,total:int64(len(payload))}})
            if e!=nil{t.Fatal(e)}
            if err:=<-checked;err!=nil||len(reply.Items)!=1||reply.Items[0].Status!=200{t.Fatal("wire framing differed",err,reply)}
        })
    }
    t.Log("MA3325 exact five signed wire framing and content-length boundaries")
}
func ma3325ReadFraming(r *http.Request,want []byte)error{
    if r.Header.Get("X-Amz-Decoded-Content-Length")!=strconv.Itoa(len(want)) || r.Header.Get("Content-Encoding")!="aws-chunked"{
        return fmt.Errorf("decoded transport headers differ")
    }
    in:=bufio.NewReader(r.Body)
    wire:=int64(0)
    for {
        line,e:=in.ReadString('\n')
        if e!=nil{return e}
        wire+=int64(len(line))
        lenHex,sig,ok:=strings.Cut(strings.TrimSuffix(line,"\r\n"),awsChunkSigMarker)
        n,err:=strconv.ParseInt(lenHex,16,32)
        if !ok||err!=nil||len(sig)!=64||n!=int64(min(len(want),authImportBatchFrame)){
            return fmt.Errorf("frame extent differs: %d remaining %d",n,len(want))
        }
        b:=make([]byte,int(n)+2)
        if _,e=io.ReadFull(in,b);e!=nil{return e}
        wire+=int64(len(b))
        if !bytes.Equal(b[:n],want[:n])||!bytes.Equal(b[n:],[]byte("\r\n")){
            return fmt.Errorf("frame body differs at size %d",n)
        }
        want=want[n:]
        if n==0{break}
    }
    if _,e:=in.ReadByte();e!=io.EOF||wire!=r.ContentLength{return fmt.Errorf("unexpected signed end or HTTP length: %v %d / %d",e,wire,r.ContentLength)}
    return nil
}
