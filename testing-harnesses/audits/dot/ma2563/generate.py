from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (r *remoteStore) fill("); b=s.index("\n}\n",a)+3
old=s[a:b]
stock=old.replace("func (r *remoteStore) fill(", "func (r *remoteStore) ma2563StockFill(",1)
assert stock!=old
Path(sys.argv[3]).write_text('package main\nimport("context";"sync";"cmp";"errors")\n'+stock)
x=old.replace("var wg sync.WaitGroup","var wg *sync.WaitGroup")
start=x.index("\t\twg.Add(1)"); end=x.index("\n\t\tlo = hi",start)
x=x[:start]+'''		if lo == 0 && hi == len(owned) {
			// A single GET has no peers in this call. The caller
			// already waits here, so a child adds no parallelism.
			r.fillRun(ctx, key, size, name, run, dst)
			return
		}
		if wg == nil {
			wg = &sync.WaitGroup{}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.fillRun(ctx, key, size, name, run, dst)
		}()'''+x[end:]
x=x.replace("\twg.Wait()","\tif wg != nil {\n\t\twg.Wait()\n\t}")
body=old[old.index("\t\t\tdone := 0"):old.index("\n\t\t}()")]
body="\n".join(line[2:] for line in body.splitlines())
x += """
// fillRun publishes pages incrementally and completes every owned page
// even when an otherwise valid response ends early.
func (r *remoteStore) fillRun(ctx context.Context, key string, size int64, name string, run []*remotePage, dst [][]byte) {
"""+body+"\n}\n"
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
