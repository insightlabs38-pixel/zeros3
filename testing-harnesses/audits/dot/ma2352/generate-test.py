from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2350'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2350SignedRangeArithmetic','MA2352SignedTypedTree').replace('MA2350 row','MA2352 row').replace('ma2350Mode','ma2352Mode').replace('MA2350CodecStateEquivalence','MA2352CodecStateEquivalence').replace('lzrcDecodeMaskA','lzrcDecodeTyped3').replace('lzrcDecodeMaskB','lzrcDecodeTypedAll').replace('\n"math/rand/v2"','')
a=s.index('func TestMA2350SelectEquivalence(');z=s.index('func TestMA2352CodecStateEquivalence',a);s=s[:a]+s[z:]
d.write_text(s)
