from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (r *packRunReader) read(')
b=s.index('// nativeColdRecords',a)
j=s.index('\tarena := r.arena[:inflate]\n',a,b)+len('\tarena := r.arena[:inflate]\n')
tail=s[j:b]
job=tail[:tail.index('\n\t\tif r.decoded')].replace('\tfor k, l := range locs {','\tdecode := func(k int) {\n\t\tl := locs[k]',1).replace('\t\t\tcontinue','\t\t\treturn')
job=job.replace('\t\t\tdst, arena = arena[:l.logical:l.logical], arena[l.logical:]','\t\t\tat := slots[k]\n\t\t\tdst = arena[at:at+int(l.logical):at+int(l.logical)]')
assert 'dst, arena' not in job
call='''	if lr77Mode != "off" && readYieldBytes == 0 && r.tight &&
		n >= 4 && n <= 64 && inflate >= lr77Minimum {
		if r.parallel77(buf, arena, got, rerr, start, sums, locs, out, errs) {
			return out, errs
		}
	}
'''
impl='''// Lab-only controls. Off preserves the original scheduler and decode loop.
var lr77Mode = cmp.Or(os.Getenv("LR77_MODE"), "off")
var lr77Helpers = 2
var lr77Minimum = 512 << 10
var lr77Runs, lr77Grants, lr77Decoded atomic.Int64
var lr77Delay time.Duration

func init() {
	if n,e:=strconv.Atoi(os.Getenv("LR77_HELPERS")); e==nil && n>0 && n<=7 { lr77Helpers=n }
	if n,e:=strconv.Atoi(os.Getenv("LR77_MIN_KIB")); e==nil && n>0 && n<=8192 { lr77Minimum=n<<10 }
	if n,e:=strconv.Atoi(os.Getenv("LR77_READ_US")); e==nil && n>0 && n<=10000 { lr77Delay=time.Duration(n)*time.Microsecond }
}

// Workers share immutable input. Each owns one output/error slot and
// its precomputed arena span. The join precedes returning any output.
func (r *packRunReader) parallel77(buf, arena []byte, got int, rerr error, start int64, sums [][32]byte, locs []packLoc, out [][]byte, errs []error) bool {
	helpers:=0
	// Same process-wide semaphore as nested DF29 block decoding.
	for helpers<min(lr77Helpers,len(locs)/2-1) && blockDecodeHelper(){helpers++}
	if helpers==0{return false}
	var slots [64]int
	at:=0
	for k,l:=range locs{
		slots[k]=at
		if l.codec!=packCodecRaw{at+=int(l.logical)}
	}
'''+job+'''
	}
	workers:=helpers+1
	var next atomic.Int32
	run:=func(i int){
		if lr77Mode=="static" {
			for k:=i*len(locs)/workers;k<(i+1)*len(locs)/workers;k++{decode(k)}
		}else{
			for k:=int(next.Add(1))-1;k<len(locs);k=int(next.Add(1))-1{decode(k)}
		}
	}
	var wg sync.WaitGroup
	for i:=1;i<workers;i++{wg.Go(func(){defer func(){<-blockDecodeHelpers}();run(i)})}
	run(0)
	wg.Wait()
	x:=0
	for k,l:=range locs{if errs[k]==nil{x+=int(l.logical)}}
	r.decoded+=x
	lr77Runs.Add(1)
	lr77Grants.Add(int64(helpers))
	lr77Decoded.Add(int64(x))
	return true
}

'''
s=s[:j]+call+s[j:b]+impl+s[b:]
k=s.index('\tgot, rerr := f.ReadAt(buf, start)\n',a)
s=s[:k]+'\tif lr77Delay != 0 { time.Sleep(lr77Delay) }\n'+s[k:]
Path(sys.argv[2]).write_text(s)
