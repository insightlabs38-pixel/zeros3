from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2325BorrowedRangeSweep','MA2326TwoChoiceRangeSweep').replace('MA2325 row','MA2326 row').replace('MA2325 chunk','MA2326 chunk')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('case 3: budget=128<<10','case 3: budget=256<<10')
repl('ma2325Borrow.Store(mode==4)','ma2325Borrow.Store(mode==3||mode==4)\n                            ma2326TwoChoices.Store(mode==4)')
Path(sys.argv[2]).write_text(s)
