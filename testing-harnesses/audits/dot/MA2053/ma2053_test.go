package main

import (
	"bytes"
	"crypto/sha256"
 "fmt"
	"os"
	"path/filepath"
			"slices"
	"strings"
	"testing"
	)

func ma2053ByRef(t *testing.T, src [][]byte, refs []xdBaseRef) [][]byte {
	t.Helper()
	var out [][]byte
	for _, r := range refs {
		var matched []byte
		for _, b := range src {
			if int64(len(b)) == r.Size && sha256.Sum256(b) == r.SHA {
				matched = b
				break
			}
		}
		if matched == nil {
			t.Fatal("unknown base in envelope")
		}
		out = append(out, matched)
	}
	return out
}
func TestMA2053ReleaseEnvelopeAndLayout(t *testing.T) {
	root := os.Getenv("LR631_CORPUS")
	for _, family := range []string{"curl", "nginx", "zstd"} {
		archive, e := filepath.Glob(filepath.Join(root, family+"-*.tar.gz"))
		if e != nil || len(archive) != 4 {
			t.Fatal("missing archived release set")
		}
		a, b, c := lr651Tar(t, archive[1]), lr651Tar(t, archive[2]), lr651Tar(t, archive[3])
		var files []string
		for k, to := range c {
			if a[k] != nil && b[k] != nil && !bytes.Equal(to, b[k]) {
				files = append(files, k)
			}
		}
		slices.SortFunc(files, func(a, b string) int {
			if n := len(c[b]) - len(c[a]); n != 0 {
				return n
			}
			return strings.Compare(a, b)
		})
		if len(files) < 3 {
			t.Fatal("need retained changed release files")
		}
		for _, path := range files[:3] {
			src, target := [][]byte{b[path], a[path]}, c[path]
			idx, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			ops := xdFromDw(idx.MatchLocal(target, 32))
			sum := sha256.Sum256(target)
			refsInput := df16Srcs(src)
   for bits:=range 16 {
    var layout [][]xdOp
    options:=xdEncOpts{span:16<<10,program:12<<10,coding:true,resid:true,demote:bits&1!=0,dict:bits&2!=0,full:bits&4!=0}
    if bits&8!=0 { options.altSpan,options.altProgram=32<<10,24<<10 }
    wanted,refs,e:=xdEncodeOpsPol(refsInput,ops,target,sum,options)
    if e!=nil {t.Fatal(e)}
    options.lay=&layout
    got, gr, e:=xdEncodeOpsPol(refsInput,ops,target,sum,options)
    if e!=nil||!bytes.Equal(wanted,got)||len(gr)!=len(refs)||len(layout)==0 {t.Fatal("layout altered envelope",family,path,bits,e)}
    for i:=range refs {if refs[i]!=gr[i]{t.Fatal("base refs differ")}}
    restored,e:=df16EngineDecode(got,ma2053ByRef(t,src,gr))
    if e!=nil||!bytes.Equal(restored,target){t.Fatal("release bytes differ",e)}
    h:=sha256.New()
    for i,frame:=range layout{
     fmt.Fprintf(h,"%d %d",i,len(frame))
     for _,op:=range frame{
      if len(op.lit)!=0||op.base<0{t.Fatal("layout includes literals")}
      fmt.Fprintf(h," %d:%d:%d:%d",op.tpos,op.n,op.base,op.off)
     }
     fmt.Fprintln(h)
    }
    t.Logf("MA2053 exact %s %q %d %x %x",family,path,bits,sha256.Sum256(got),h.Sum(nil))
   }
  }
 }
}
