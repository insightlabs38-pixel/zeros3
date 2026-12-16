from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
s=s.replace('"testing"','"testing"\n "time"\n "syscall"\n "unsafe"',1)
s=s.replace("TestMA4520SignedTreeRecipePressure","TestMA4526WarmFlatSignedReplay").replace("[]int{0, 256}","[]int{0}").replace("[]int64{1 << 20, 16 << 20}","[]int64{16 << 20}")
anchor='\t\t\tproof, e := s.Verify(true)'
if anchor not in s:
    print(s[-550:])
    raise AssertionError(anchor)
s=s.replace(anchor,'''            var before,after syscall.Timespec
            cpu:=func(x *syscall.Timespec){
                _,_,e:=syscall.Syscall(syscall.SYS_CLOCK_GETTIME,2,uintptr(unsafe.Pointer(x)),0)
                if e!=0{t.Fatal(float64(e))}
            }
            cpu(&before)
            start:=time.Now()
            served0:=s.rep.rangeReads.Load()
            for i:=0;i<384;i++{
                name:=names[i%2]
                f:=files[name]
                x:=f.sp[(i*137+13)%len(f.sp)]
                a,n:=x.Lo,min(x.Hi-x.Lo,64)
                st,b,e:=c.signAndDo(t.Context(),http.MethodGet,"/b/"+name+".vortex",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,a+n-1)})
                ok4494(t,e)
                if st.StatusCode!=206||!bytes.Equal(b,f.b[a:a+n]){t.Fatal("signed measured header",name,a,n)}
            }
            elapsed:=time.Since(start)
            cpu(&after)
            if s.rep.rangeReads.Load()-served0!=384{t.Fatal("warm fallback")}
            t.Logf("MA4526 timed_ranges=384 wall_ns=%d cpu_ns=%d",elapsed.Nanoseconds(),
                (after.Sec-before.Sec)*1_000_000_000+after.Nsec-before.Nsec)
'''+anchor,1)
b.write_text(s)
