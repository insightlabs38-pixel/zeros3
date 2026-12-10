from pathlib import Path
s=Path("ma864/src/ma864_test.go").read_text().replace("ma864","ma867").replace("MA864","MA867").replace("PreparedRangeCost","WholeCost")
s=s.replace('"strings"\n','').replace('"pebble-v7", ','')
i=s.index('if name == "pebble-v7"');j=s.index('mustOK(t, e)',i);s=s[:i]+s[j:]
i=s.index("ranges := ");j=s.index("for r := range 9",i)
s=s[:i]+"""rng := byteRange{0,int64(len(b))-1}
   got:=l.read("wide.sst",rng)
   if !bytes.Equal(got,b) || ma867WholeCalls.Load()==0 {t.Fatalf("full baseline did not hit SST Decode: %d",ma867WholeCalls.Load())}
   """+s[j:]
s=s.replace("count, w, cpu0 := ma867Calls.Load(), time.Now(), ma867CPU()", "count, short, w, cpu0 := ma867WholeCalls.Load(), ma867RangeCalls.Load(), time.Now(), ma867CPU()")
i=s.index("for _, rg := range ranges");j=s.index("wall, cpu",i)
s=s[:i]+"""got:=l.read("wide.sst",rng)
     if !bytes.Equal(got,b) {t.Fatal("whole differs")}
     """+s[j:]
i=s.index("if ma867Calls.Load()");j=s.index("t.Logf",i)
s=s[:i]+"""if ma867WholeCalls.Load()-count!=1 || ma867RangeCalls.Load()!=short {t.Fatalf("whole route count=%d; range count=%d",ma867WholeCalls.Load()-count,ma867RangeCalls.Load()-short)}
     """+s[j:]
s=s.replace("len(ranges)","1")
Path("ma867/src/ma867_test.go").write_text(s)
