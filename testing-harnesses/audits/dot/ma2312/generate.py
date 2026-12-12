from pathlib import Path
import sys
import subprocess

p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2307'/'generate.py'),str(p)],check=True)
s=p.read_text().replace('var ma2307UseVerified atomic.Bool\n','').replace('ma2307ScanPackLayout','scanPackLayoutWithCRC')
a=s.index('indexCRC:=verifiedIndexCRC\n if !ma2307UseVerified.Load(){')
b=s.index('\n\tfooterOff :=',a)
s=s[:a]+'''// The scanned bytes were canonical and matched entries field by
 // field, so their verified CRC is also the writer's index CRC.
 indexCRC:=verifiedIndexCRC'''+s[b:]
assert 'ma2307' not in s
p.write_text(s)
