"""Additional readers using one output and capacity of that output.
Repeated capacities can refer to the same physical arena. No RSS inference."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
s=s.replace('before := current()', '''r0,l0,c0:=counter("OutputReaders"),counter("OutputBytes"),counter("OutputCapacity")
 before := current()''')
s=s.replace('after := current()', '''after := current()
 fmt.Printf("cohort=%s shares=%d logical=%d capacities=%d\\n",spec,counter("OutputReaders")-r0,counter("OutputBytes")-l0,counter("OutputCapacity")-c0)''')
Path(sys.argv[2]).write_text(s)
