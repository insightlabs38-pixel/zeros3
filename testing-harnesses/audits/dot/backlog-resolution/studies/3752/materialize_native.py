from pathlib import Path
p=Path(__file__).parent;core=p.joinpath('mumbling.go').read_text();i=core.index('const mumblingMax3752');tail=p.joinpath('native-tail.go.txt').read_text();st=p.joinpath('standalone_test.go').read_text();a=st.index('type mbCount3752');b=st.index('func TestMumblingStandalone3752')
p.joinpath('regression_test.go').write_text('package main\nimport("fmt";"io";"math/bits";"sort";"context";"crypto/sha256";"encoding/binary";"encoding/json";"os";"testing";"math/rand";"reflect")\n'+core[i:]+st[a:b]+tail)
