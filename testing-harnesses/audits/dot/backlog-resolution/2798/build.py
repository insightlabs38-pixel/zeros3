from pathlib import Path
import difflib
s=Path('/tmp/zs-base235/zeros3.go').read_text()
at=s.index('// foldNow decides whether a commit')
helper='''// ftShadowDebt bounds logical bytes in older extent rows shadowed by
// the current representation. It is a fold heuristic, not a live-set or
// physical-byte calculation. Equal final extent rows do not add debt.
// Call only for bounded overlay geometry; stop at the fold threshold.
func (v *ftView) ftShadowDebt(limit int64) (int64, error) {
	keys := map[string]bool{}
	for _, r := range v.runs {
		for _, k := range r.keys {
			if len(k) > 8 && k[8] == ftKindExtent {
				keys[k] = true
			}
		}
	}
	if v.delta != nil {
		for _, b := range v.delta.blocks {
			for _, r := range b {
				if len(r.key) > 8 && r.key[8] == ftKindExtent {
					keys[r.key] = true
				}
			}
		}
	}
	base := ftView{s: v.s, kind: v.kind, tree: v.tree}
	var sum int64
	for k := range keys {
		last, _, err := v.get(k)
		if err != nil {
			return 0, err
		}
		add := func(old []byte) error {
			if old == nil || bytes.Equal(old, last) {
				return nil
			}
			x, err := ftDecodeExtent(k, old)
			if err != nil {
				return err
			}
			sum += min(x.n, limit-sum)
			return nil
		}
		old, ok, err := base.get(k)
		if err != nil {
			return 0, err
		}
		if ok {
			if err := add(old); err != nil {
				return 0, err
			}
		}
		for _, r := range v.runs {
			if j, ok := slices.BinarySearch(r.keys, k); ok {
				if err := add(r.vals[j]); err != nil {
					return 0, err
				}
			}
		}
		if sum >= limit {
			return limit, nil
		}
	}
	return sum, nil
}

'''
x=s[:at]+helper+s[at:]
old='if t.clean || n > ftOverlayBytes || t.dead > ftDeadBytes || v.tree.n == 0 && n > int64(ftNodeMin) || len(v.runs)+1 >= volMaxRuns {\n\t\treturn true, nil\n\t}'
new='''if t.clean || n > ftOverlayBytes || v.tree.n == 0 && n > int64(ftNodeMin) || len(v.runs)+1 >= volMaxRuns {
		return true, nil
	}
	if t.dead > ftDeadBytes {
		// Repeated edits of the same rows can inflate the accumulated debt.
		// Recount only at the existing threshold and only for the already
		// bounded overlay. Any inconclusive lookup retains the old fold path.
		debt, err := v.ftShadowDebt(ftDeadBytes + 1)
		if err != nil || debt > ftDeadBytes {
			return true, nil
		}
		t.dead = debt
	}'''
assert x.count(old)==1
x=x.replace(old,new,1)
Path('studies/2798/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),x.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
t=Path('studies/2797/regression_test.go').read_text().replace("TestBacklogTreeShadowDebt2797","TestBacklogTreeShadowNative2798")
# Use exact native helper in the regression, independent full oracle retained.
t=t.replace('bound, e := shadowDebt2797(&r.st.view)','bound, e := r.st.view.ftShadowDebt(1<<62)')
t=t.replace('folds := 0','folds := 0\n\t\t\tphysicalFolds := 0',1)
t=t.replace('if next.dead < last.dead {','if len(next.runs)==0 && len(last.runs)>0 { physicalFolds++ }\n\t\t\t\tif next.dead < last.dead {',1)
t=t.replace('t.Logf("shadow variants=%d peak=%d selective=%s full=%s", variants, peakShadow, totalSelective, totalFull)','''if variants==1 && physicalFolds!=0 {t.Fatal("identical data unexpectedly caused physical fold",physicalFolds)}
			t.Logf("native shadow variants=%d peak=%d selective=%s full=%s physical-folds=%d", variants, peakShadow, totalSelective, totalFull,physicalFolds)''',1)
# Remove the duplicate reference helper, leave full oracle.
a=t.index('// Estimate only shadowed extent-row')
b=t.index('func fullShadowDebt2797',a)
t=t[:a]+t[b:]
t=t.replace('\n\t"slices"','')
t+='''

func TestBacklogTreeShadowHighDebt2798(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 tr,e:=s.FileTreeCreate();must(e)
 w,e:=s.FileTreeOpen(tr.Tree,tr.Gen);must(e)
 const width=1<<20
 for i:=0;i<20;i++{at:=(i%8)*width;must(w.Apply(&FileTreeOp{Op:"put",Path:fmt.Sprintf("/large-%02d",i),Data:raw[at:at+width]}))}
 for i:=0;i<1024;i++{must(w.Apply(&FileTreeOp{Op:"put",Path:fmt.Sprintf("/item-%04d",i),Data:raw[10000+i*64:10064+i*64]}))}
 first,e:=w.Commit();must(e);must(w.Close())
 w,e=s.FileTreeOpen(tr.Tree,first.Gen);must(e)
 for i:=0;i<18;i++{must(w.Apply(&FileTreeOp{Op:"remove",Path:fmt.Sprintf("/large-%02d",i)}))}
 // Nonidentical old rows still count even if several files share data.
 shadow,e:=w.st.view.ftShadowDebt(ftDeadBytes+1);must(e)
 if shadow!=ftDeadBytes+1||w.dead<=ftDeadBytes{t.Fatal("genuine high debt bound",w.dead,shadow)}
 next,e:=w.Commit();must(e);must(w.Close())
 if len(next.runs)!=0||next.dead!=0{t.Fatal("genuine high debt not folded",next.dead,len(next.runs))}
 old,e:=s.FileTreeOpenReader(tr.Tree,first.Gen);must(e)
 f,e:=old.Open("/large-00");must(e);buf:=make([]byte,width);n,e:=f.ReadAt(buf,0);must(e);if n!=width||!bytes.Equal(buf,raw[:width]){t.Fatal("old data")};must(old.Close())
 current,e:=s.FileTreeOpenReader(tr.Tree,next.Gen);must(e)
 if _,e=current.Stat("/large-00");e==nil{t.Fatal("removed path")}
 f,e=current.Open("/large-19");must(e);n,e=f.ReadAt(buf,0);must(e);if n!=width||!bytes.Equal(buf,raw[3*width:4*width]){t.Fatal("current data")};must(current.Close())
 // Explicit existing clean must still fold even when exact data is unchanged.
 w,e=s.FileTreeOpen(tr.Tree,next.Gen);must(e);w.clean=true
 must(w.Apply(&FileTreeOp{Op:"put",Path:"/large-19",Data:raw[3*width:4*width],Mtime:"@1800000000.000000000"}))
 final,e:=w.Commit();must(e);must(w.Close())
 if len(final.runs)!=0||final.dead!=0{t.Fatal("explicit fold skipped")}
 verify,e:=s.Verify(true);must(e);if !verify.OK(){t.Fatal(verify.Issues)}
 t.Logf("native genuine logical old-row debt saturated at %d; actual fold and explicit clean/old-current exact, deep",shadow)
}
'''
Path('studies/2798/regression_test.go').write_text(t)
