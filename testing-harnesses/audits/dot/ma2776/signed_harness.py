from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("TestMA2765SignedSharedRefresh","TestMA2776SignedSharedProbe")
s=s.replace("initial := len(b9Groups(t, dir))","initial := len(b9Groups(t, dir))\n\tvar wall,cpu time.Duration")
s=s.replace("\t\t\tserver.ServeHTTP(resp, req)", "\t\t\tc,t0:=df72CPU(),time.Now()\n\t\t\tserver.ServeHTTP(resp, req)\n\t\t\twall+=time.Since(t0);cpu+=df72CPU()-c")
s=s.replace('t.Log("MA2765: 288 exact signed responses, 96 observed new records, exact 1536 reopened objects")','t.Logf("MA2776Signed arm=%s pair=%s requests=288 updates=96 reopened=1536 wall=%d cpu=%d",os.Getenv("MA2766_MODE"),os.Getenv("MA2776_PAIR"),wall.Nanoseconds(),cpu.Nanoseconds())')
assert "MA2776Signed arm=" in s and "wall+=" in s
Path(sys.argv[2]).write_text(s)
