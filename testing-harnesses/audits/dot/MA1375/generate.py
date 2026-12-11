from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1374/src/zeros3.go').read_text()
a='var ma1374CompressedScratch atomic.Bool\n\n'
assert s.count(a)==1
s=s.replace(a,'').replace('ma1374CompressedScratch.Load() && ','')
assert 'ma1374' not in s
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1370/src/ma1370_fallback_test.go').read_text().replace('MA1370','MA1375')
t=t.replace('"compressed", "loose"','"compressed", "oversized", "loose"')
t=t.replace('if name == "compressed" {','if name == "compressed" || name == "oversized" {')
a='fields = map[string]string{"test-note": string(bytes.Repeat([]byte("manifest text "), 64))}'
assert t.count(a)==1
t=t.replace(a,a+'\n if name=="oversized"{ fields["test-note"] = string(bytes.Repeat([]byte("manifest text "),210)) }')
t=t.replace('(name == "raw" || name == "legacy-zmf2")','(name == "raw" || name == "legacy-zmf2" || name == "compressed")')
a='expect := make([]string, len(page.contents))'
assert t.count(a)==1
t=t.replace(a,'''var deflate,preset int
            ps:=s.packSnap()
            for _,row:=range page.contents{
               if loc,ok:=ps.lookup(row.entry.manifestSHA256);ok{
                   switch loc.codec {
                   case packCodecDeflate: deflate++
                   case packCodecPreset: preset++
                   }
               }
            }
            if (name=="compressed"||name=="oversized")&&deflate+preset<len(page.contents)*3/4 {
              t.Fatal("expected real compressed record population",name,deflate,preset)
            }
            t.Logf("MA1375 case=%s deflate=%d preset=%d",name,deflate,preset)
            '''+a)
a='''			resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)'''
b='''			for slot:=range 4{
                slot:=slot
                t.Run(fmt.Sprintf("signed-%d",slot),func(t *testing.T){
                    t.Parallel()
                    resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)'''
assert t.count(a)==1
# Parent cleanup closes the server and store only after all parallel children.
t=t.replace('defer s.Close()','t.Cleanup(func(){mustOK(t,s.Close())})').replace('defer server.Close()','t.Cleanup(server.Close)')
t=t.replace(a,b)
a='''		})
	}
}
'''
assert t.endswith(a)
t=t[:-len(a)]+'''                })
            }
'''+a
(p/'src/ma1375_fallback_test.go').write_text(t)
(p/'src/ma1375_test.go').write_text((q/'ma1370/src/ma1370_test.go').read_text().replace('MA1370','MA1375'))
