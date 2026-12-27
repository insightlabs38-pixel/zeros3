package main
import(
 "bytes";"context";"crypto/sha256";"encoding/json";"fmt";"io";"net/http/httptest";"os";"path/filepath";"reflect";"runtime";"slices";"testing";"time"
)
func TestBacklogStateWindowSelective2380(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 dir:="/tmp/zs-resume/studies/2329"
 b,e:=os.ReadFile(filepath.Join(dir,"large-manifest.json"));must(e);var m struct{EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&m))
 events,e:=os.ReadFile(filepath.Join(dir,"large-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=m.EventsSHA256{t.Fatal("fixture")}
 // Use exact source record identities, path keys and timestamps, not invented rows.
 var keyset=map[string]bool{};var low,high int64
 for _,p:=range bytes.Split(bytes.TrimSuffix(events,[]byte{'\n'}),[]byte{'\n'}){var row struct{Key string `json:"key"`;T int64 `json:"t"`};must(json.Unmarshal(p,&row));keyset[row.Key]=true;if low==0||row.T<low{low=row.T};if row.T>high{high=row.T}}
 keys:=make([]string,0,len(keyset));for k:=range keyset{keys=append(keys,k)};slices.Sort(keys);if len(keys)<2048{t.Fatal("fixture too small",len(keys))}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));hold:=s.maintRun.hold();defer hold()
 cred:=Credentials{AccessKeyID:"LOCAL2380",SecretAccessKey:"WindowSelectiveFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 client:=func(kind string)*streamStateClient{sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);c,e:=newStreamStateClient(sc,kind);must(e);return c}
 sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);cut:=len(events)/2+bytes.IndexByte(events[len(events)/2:],'\n')+1
 _,e=sc.append(t.Context(),bytes.NewReader(events[:cut]),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
 specs:=[]StreamStateSpec{{Kind:"latest",Key:"key",ID:"id",Op:"op",Order:"time"},{Kind:"window",Key:"key",ID:"id",Value:"t",Width:604800*1000000}}
 for i:=range specs{sp:=&specs[i];_,e=client(sp.Kind).build(t.Context(),StreamStateBuild{Spec:sp});must(e)}
 _,e=sc.append(t.Context(),bytes.NewReader(events[cut:]),StreamAppendConfig{At:-1});must(e)
 for i:=range specs{sp:=&specs[i];_,e=client(sp.Kind).build(t.Context(),StreamStateBuild{});must(e)}
 for _,sp:=range specs{if sp.Kind!="window"{continue}
  var queries []StateQuery
  for _,n:=range []int{0,1,16,31,32,128,1024,2048}{q:=StateQuery{Deleted:true};for j:=range n{q.Keys=append(q.Keys,keys[(j*7919)%len(keys)])};if n>0{q.Keys=append(q.Keys,q.Keys[0],"not-a-real-path")};queries=append(queries,q)}
  lo,hi:=(low+(high-low)/3)*1000000,(low+2*(high-low)/3)*1000000
  queries=append(queries,StateQuery{Keys:keys[:1024],From:&lo,To:&hi},StateQuery{Keys:keys[:128],From:&hi,To:&lo},StateQuery{Keys:keys[:128],Generation:1},StateQuery{Keys:keys[:128],Deleted:false})
  for i,q:=range queries{
   a:=client(sp.Kind);want,g,ss,e:=a.query(t.Context(),q);must(e)
   b:=client(sp.Kind);got,gg,sss,e:=b.querySelective2380(t.Context(),q);must(e)
   if !reflect.DeepEqual(want,got)||!reflect.DeepEqual(g,gg)||!reflect.DeepEqual(ss,sss)||b.stats.StateBytes>a.stats.StateBytes||b.stats.BlocksRead>a.stats.BlocksRead{t.Fatal("exact query differs",sp.Kind,i,a.stats,b.stats)}
   if i==0||i==3||i==5||i==7||i==8{for rep:=0;rep<2;rep++{for k:=0;k<2;k++{arm:=(rep+k)%2;c:=client(sp.Kind);runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=time.Now();var rows []StateEntry;if arm==0{rows,_,_,e=c.query(t.Context(),q)}else{rows,_,_,e=c.querySelective2380(t.Context(),q)};must(e);elapsed:=time.Since(start);runtime.ReadMemStats(&y);if !reflect.DeepEqual(want,rows){t.Fatal("panel output")};t.Logf("kind=%s keys=%d arm=%d rep=%d rows=%d requests=%d statebytes=%d alloc=%d wall=%s",sp.Kind,len(q.Keys),arm,rep,len(rows),c.stats.Requests,c.stats.StateBytes,y.TotalAlloc-x.TotalAlloc,elapsed)}}}
  }
 }
 for _,gen:=range []uint64{1,2}{proof,e:=client("window").verify(t.Context(),gen);must(e);if !proof.Rebuilt||len(proof.Problems)!=0{t.Fatal("native full state proof",proof)}}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}

func (c *streamStateClient) querySelective2380(ctx context.Context, q StateQuery) ([]StateEntry, *stateGen, *StreamStateSpec, error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	g := cat.gen(q.Generation)
	if g == nil {
		return nil, nil, nil, fmt.Errorf("stream state: %s has no generation %d (kept: %s)", c.name, q.Generation, stateKept(cat))
	}
	sp := &cat.Spec
	var selectedKeys []string
	if sp.Kind == "window" && len(q.Keys) != 0 {
		selectedKeys = slices.Clone(q.Keys)
		slices.Sort(selectedKeys)
	}
	merged := map[string][]byte{}
	take := func(k, v []byte) error {
		if old, ok := merged[string(k)]; ok {
			m, err := stateMerge(sp, k, old, v)
			if err != nil {
				return err
			}
			merged[string(k)] = m
		} else {
			merged[string(k)] = bytes.Clone(v)
		}
		return nil
	}
	// The oldest run first, so that merging sees values in the order of the runs.
	for i := len(g.Runs) - 1; i >= 0; i-- {
		ix, err := c.index(ctx, g.Runs[i])
		if err != nil {
			return nil, nil, nil, err
		}
		blocks := map[int][][]byte{} // block -> keys asked for in it (nil: all of it)
		switch {
		case len(q.Keys) > 0 && sp.Kind == "latest":
			for _, k := range q.Keys {
				kk := append([]byte{'k'}, k...)
				if b := ix.blockOf(kk); b >= 0 {
					blocks[b] = append(blocks[b], kk)
				}
			}
		default:
			lo, hi := []byte{'k'}, []byte{'l'}
			if sp.Kind == "window" {
				lo, hi = []byte{'w'}, []byte{'x'}
				if q.From != nil {
					lo = stateWindowKey(*q.From, nil)
				}
				if q.To != nil {
					hi = stateWindowKey(*q.To, nil)
				}
			}
			for b := range ix.blocks {
				last := []byte{0xff}
				if b+1 < len(ix.blocks) {
					last = ix.blocks[b+1].first
				}
				if bytes.Compare(last, lo) > 0 && bytes.Compare(ix.blocks[b].first, hi) < 0 {
					blocks[b] = nil
				}
			}
			_ = hi
		}
		order := make([]int, 0, len(blocks))
		for b := range blocks {
			order = append(order, b)
		}
		slices.Sort(order)
		for _, b := range order {
			if len(selectedKeys) != 0 && b+1 < len(ix.blocks) {
				lo, hi := ix.blocks[b].first, ix.blocks[b+1].first
				if len(lo) >= 9 && len(hi) >= 9 && lo[0] == 'w' && bytes.Equal(lo[:9], hi[:9]) {
					at, _ := slices.BinarySearch(selectedKeys, string(lo[9:]))
					if at == len(selectedKeys) || selectedKeys[at] >= string(hi[9:]) {
						continue
					}
				}
			}
			data, err := c.block(ctx, ix, b)
			if err != nil {
				return nil, nil, nil, err
			}
			want := blocks[b]
			if err := stateBlockEntries(data, func(k, v []byte) error {
				if want != nil && !slices.ContainsFunc(want, func(w []byte) bool { return bytes.Equal(w, k) }) {
					return nil
				}
				if !stateSelected(sp, &q, k) {
					return nil
				}
				return take(k, v)
			}); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]StateEntry, 0, len(keys))
	for _, k := range keys {
		e, err := stateEntryOf(sp, []byte(k), merged[k])
		if err != nil {
			return nil, nil, nil, err
		}
		if e.Deleted && !q.Deleted {
			continue
		}
		out = append(out, e)
	}
	c.stats.Generation, c.stats.End = g.Gen, g.End
	return out, g, sp, nil
}
