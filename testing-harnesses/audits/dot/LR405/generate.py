from pathlib import Path
p=Path(__file__).resolve().parent
r=(p.parent/'lr403/receipt_test.go').read_text()
a=r.index('type lr403Entry');b=r.index('func lr403Ctx',a)
(p/'src'/'lr405_loader_test.go').write_text('package main\nimport ("testing";"os";"encoding/binary";"encoding/json";"fmt")\n'+r[a:b])
