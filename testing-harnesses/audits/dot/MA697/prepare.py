from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('\tfor k := range c.params {')
b=s.index('\n\treturn c\n}',a)
s=s[:a]+'''\tc.params = rgPlanParamSet(exe, build, js, sw, trusted && !exeIdent)'''+s[b:]
a=s.index('// key binds the cache parameters')
s=s[:a]+'''// rgPlanParamSet hashes the common executable identity once, not once for
// each possible kind. Explicit producer identities retain the same bytes.
func rgPlanParamSet(exe [32]byte, build string, js, sw []byte, trusted bool) (params [256][32]byte) {
    end := make([]byte, 0, len(build)+len(js)+len(sw)+3)
    end = append(end, build...)
    end = append(end, 0)
    end = append(end, js...)
    end = append(end, 0)
    end = append(end, sw...)
    end = append(end, 0)
    base := make([]byte, 0, len(rgPlanCacheVersion)+1+9+2*sha256.Size+1+len(end))
    base = append(base, rgPlanCacheVersion...)
    base = append(base, 0)
    n := len(base)
    data := append(base, "exe "...)
    data = hex.AppendEncode(data, exe[:])
    data = append(data, 0)
    data = append(data, end...)
    fallback := sha256.Sum256(data)
    for k := range params {
        params[k] = fallback
    }
    if trusted {
        for k, producer := range rgProducerSums {
            if producer == "" { continue }
            data = append(base[:n], "producer "...)
            data = append(data, producer...)
            data = append(data, 0)
            data = append(data, end...)
            params[k] = sha256.Sum256(data)
        }
    }
    return params
}

'''+s[a:]
Path(argv[2]).write_text(s)
