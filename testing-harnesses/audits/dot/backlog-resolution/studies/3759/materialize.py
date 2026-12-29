from pathlib import Path
p=Path(__file__).parent;core=p.parent.joinpath('3752/mumbling.go').read_text();i=core.index('const mumblingMax3752');tail=p.joinpath('native-tail.go.txt').read_text()
p.joinpath('regression_test.go').write_text('package main\nimport("fmt";"io";"math/bits";"sort";"context";"crypto/sha256";"encoding/binary";"encoding/json";"os";"testing";"strings";"bytes";"reflect";"path/filepath")\n'+core[i:]+tail)
