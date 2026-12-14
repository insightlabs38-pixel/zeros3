from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("TestMA3264IndependentProofsDuplicateOnePieceRead","TestMA3270IndependentProofsShareOnePieceRead").replace("MA3264 exact proofs","MA3270 exact proofs")
s=s.replace("const bodies = 8","const bodies = 8\n ma3270Share.Store(true)\n defer ma3270Share.Store(false)",1)
i=s.index("\t\t\t\ttimeout := time.NewTimer")
j=s.index("\t\t\t\topen()",i)
s=s[:i]+'''                for until:=time.Now().Add(5*time.Second);ma3270Joined.Load()<bodies-1 && time.Now().Before(until);time.Sleep(time.Millisecond){}
'''+s[j:]
i=s.index("\t\t\texpected := int64(1)")
j=s.index("\n\t\t\tt.Logf(",i)
s=s[:i]+'''            if got:=storage.Load();got!=1{t.Fatalf("shared proof storage reads=%d want 1",got)}
            if parallel && ma3270Joined.Load()!=bodies-1{t.Fatal("not one overlapping cohort",ma3270Joined.Load())}
'''+s[j:]
s=s.replace('t.Run(fmt.Sprint(parallel), func(t *testing.T) {','t.Run(fmt.Sprint(parallel), func(t *testing.T) {\nma3270Joined.Store(0)',1)
b.write_text(s)
