from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def swap(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
swap('type authCtx struct {', '''// An operation sees no recipe memo at all unless it reaches the wide Parquet path.
type authPQBase struct {
	id      [32]byte
	recipe  *repPQRecipe
	tried   bool
}

type authCtx struct {''')
swap('''	pqBase       [32]byte
	pqBaseSaw    bool
	pqBaseDone   bool
	pqBaseRecipe *repPQRecipe
	win          *packWindows''','''	pqBase *authPQBase
	win    *packWindows''')
swap('''	q := x.pqBaseRecipe
	if !x.pqBaseSaw {
		x.pqBase, x.pqBaseSaw = c.ID, true
		x.pmu.Unlock()
		_, err := repSCParquetRangeTo(c, w, off, n)
		return err
	}
	eligible := c.ID == x.pqBase
	cache := eligible && !x.pqBaseDone
	if cache {
		x.pqBaseDone = true // a concurrent reader may reparse; only one can retain
	}
	x.pmu.Unlock()''','''	base := x.pqBase
	if base == nil {
		x.pqBase = &authPQBase{id: c.ID}
		x.pmu.Unlock()
		_, err := repSCParquetRangeTo(c, w, off, n)
		return err
	}
	q := base.recipe
	eligible := c.ID == base.id
	cache := eligible && !base.tried
	if cache {
		base.tried = true // a concurrent reader may reparse; only one can retain
	}
	x.pmu.Unlock()''')
swap('x.pqBaseRecipe = q','base.recipe = q')
p.write_text(s)
