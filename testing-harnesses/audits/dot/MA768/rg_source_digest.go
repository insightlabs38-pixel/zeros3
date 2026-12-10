package main
import ("os"; "fmt"; "bytes";"crypto/sha256";"slices";"go/token";"go/scanner";"encoding/binary")
func main(){ b,e:=os.ReadFile(os.Args[len(os.Args)-1]);if e!=nil{panic(e)};fmt.Printf("%x\n",rgSourceDigest(b))}
func rgSourceDigest(src []byte) [32]byte {
	for _, name := range []string{"rgProducerSums", "rgProducerSource"} {
		begin, end := []byte("// BEGIN "+name+"\n"), []byte("\n// END "+name)
		if i := bytes.Index(src, begin); i >= 0 {
			if j := bytes.Index(src[i:], end); j >= 0 {
				src = append(slices.Clip(src[:i+len(begin)]), src[i+j:]...)
			}
		}
	}
	fset := token.NewFileSet()
	var sc scanner.Scanner
	var bad bool
	sc.Init(fset.AddFile("zeros3.go", -1, len(src)), src, func(token.Position, string) { bad = true }, 0)
	h := sha256.New()
	var b []byte
	for {
		_, tok, lit := sc.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON {
			lit = ""
		}
		b = append(b[:0], byte(tok), byte(tok>>8))
		b = binary.AppendUvarint(b, uint64(len(lit)))
		h.Write(append(b, lit...))
	}
	var out [32]byte
	if bad {
		return out // unscannable: never equal to a generated digest
	}
	h.Sum(out[:0])
	return out
}
