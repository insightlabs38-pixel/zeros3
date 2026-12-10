from pathlib import Path
s=Path("ma901/src/ma901_test.go").read_text().replace("ma901","ma904").replace("MA901","MA904")
s=s.replace("TestMA904NativeSQLiteLongScratch","TestMA904NativeSQLiteLongGate")
s=s.replace('"plain4k", "mixed4k", "mixed16k", "mixed64k"','"ordinary4k","plain16k","plain64k","overflow16k","overflow64k"')
a=s.index('if (whole &&');j=s.index("t.Logf(",a)
s=s[:a]+'''active:=arm==1 && (name=="overflow16k"||name=="overflow64k") && (whole||w>=512<<10)
 if (whole && (m!=int64(len(ranges))||n!=0)) || (!whole&&(m!=0||n!=int64(len(ranges)))) || (active!=(f>0)){t.Fatalf("unexpected native scratch route: expected=%v reuse=%d",active,f)}
 '''+s[j:]
assert '"plain16k"' in s and "active!=(f>0)" in s
Path("ma904/src/ma904_test.go").write_text(s)
