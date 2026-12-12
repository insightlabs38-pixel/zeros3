package main

import (
 "bytes"
 "compress/flate"
 "io"
 "testing"
)

func TestMA2286WriterLifetime(t *testing.T) {
 lazy := newPackCompressor()
 eager := newPackCompressor()
 fw, err := flate.NewWriter(io.Discard, packDeflateLevel)
 mustOK(t, err)
 eager.fw = fw
 small := bytes.Repeat([]byte("small JSON payloads repeat physical keys\n"), 15)
 large := bytes.Repeat(small, 40)
 if len(small) > packPresetMaxRecord || len(large) <= packPresetMaxRecord {t.Fatal("invalid fixture sizes")}
 var independent *flate.Writer
 for i, body := range [][]byte{small,small,nil,large,small,large} {
  want, wantCodec := eager.encode(body)
  got, gotCodec := lazy.encode(body)
  if wantCodec != gotCodec || !bytes.Equal(want,got) { t.Fatalf("case %d changed codec/payload",i) }
  if i < 3 && lazy.fw != nil { t.Fatalf("case %d needlessly initialized writer",i) }
  if i == 3 {
   independent = lazy.fw
   if independent == nil || gotCodec != packCodecDeflate { t.Fatal("ordinary DEFLATE path not exercised") }
  }
  if i >= 3 && independent != lazy.fw { t.Fatal("ordinary writer was replaced after initialization") }
 }
}
