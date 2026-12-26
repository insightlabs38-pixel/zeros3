from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
replace('// authPlanCache carries the expensive results of a plan-only pass into the\n', '''// authWindowPriceKey describes the native window representation and pricing
// inputs. The target is the outer cache key; a stale plan never reuses it.
type authWindowPriceKey struct {
 base [32]byte
 window, segment int64
 depth int
 coded, resid, demote, current, pinned bool
}

// authPlanCache carries the expensive results of a plan-only pass into the
''')
replace('winAdded  map[[32]byte]int64    // plan-only added bytes of windowed deltas','''winAdded  map[[32]byte]int64    // plan-only added bytes of windowed deltas
 winPriceKeys map[[32]byte]authWindowPriceKey''')
replace('winAdded: map[[32]byte]int64{}, winSketch:', 'winAdded: map[[32]byte]int64{}, winPriceKeys: map[[32]byte]authWindowPriceKey{}, winSketch:')
replace('if c := pol.cache; c != nil && c.winAdded[o.sha] != 0 {','''priceKey := authWindowPriceKey{base:bo.sha,window:wp.Window,segment:wp.Segment,depth:depth,coded:wp.Coded,resid:wp.Resid,demote:wp.Demote,current:pol.PriceCurrentStorage,pinned:bo.hasRec}
 if c := pol.cache; c != nil && !c.stale && c.winAdded[o.sha] != 0 && c.winPriceKeys[o.sha] == priceKey {''')
replace('c.winAdded[o.sha] = added','''c.winAdded[o.sha] = added
   if c.winPriceKeys == nil {c.winPriceKeys = make(map[[32]byte]authWindowPriceKey)}
   c.winPriceKeys[o.sha] = priceKey''')
Path(sys.argv[2]).write_text(s)
