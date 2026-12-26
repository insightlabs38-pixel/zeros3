import pathlib,sys,difflib,subprocess
b=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);held=pathlib.Path(sys.argv[3]).read_text();s=b.read_text()
a=held.index('func gf2IndexSource(');z=held.index('\nfunc gf2IndexSourceRange(',a);old=held[a:z]
new=old.replace('var seen [buckets / 64]uint64','''estimateAt := func(marked int) float64 {
        return -buckets * math.Log1p(-float64(marked)/buckets) * sample
    }
    lo, hi := 0, buckets
    for lo < hi {
        mid := (lo + hi) / 2
        if estimateAt(mid) > float64(slots)/4 { hi = mid } else { lo = mid+1 }
    }
    cutoff := lo
    var seen [buckets / 64]uint64
    marked := 0''').replace('seen[at>>6] |= 1 << (at & 63)','''mask := uint64(1) << (at & 63)
            if seen[at>>6]&mask == 0 {
                marked++
                if marked >= cutoff { return slots }
                seen[at>>6] |= mask
            }''').replace('marked := 0\n\tfor _, v := range seen {\n\t\tmarked += bits.OnesCount64(v)\n\t}', '').replace('estimate := -buckets * math.Log1p(-float64(marked)/buckets) * sample','estimate := estimateAt(marked)')
new=subprocess.check_output(["gofmt"],input=("package main\n"+new).encode()).decode().split("\n\n",1)[1].rstrip()+"\n"
assert new.count('marked := 0')==1 and old!=new
a0=s.index('func gf2IndexSource(');z0=s.index('\nfunc gf2IndexSourceRange(',a0)
out=s[:a0]+new+s[z0:];(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
