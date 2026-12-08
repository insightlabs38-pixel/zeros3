import hashlib,pathlib,sys
raw=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(raw).hexdigest()=='9d83faaa1d22e510da8dbac625d47932b92b46085b478292aca2457ba0e3e75e'
s=raw.decode()
def fn(name, orig, new):
 global s
 i=s.index('\nfunc '+name)
 j=s.find('\nfunc ',i+1); j=len(s) if j<0 else j
 a=s[i:j]; assert a.count(orig)==1,(name,orig)
 s=s[:i]+a.replace(orig,new)+s[j:]
decl='''// LR302 audit-only counters; use atomics because locator inventory can load off-thread.
var lr302ReloadCalls, lr302OpenedIndexes, lr302InventoryNanos atomic.Int64
var lr302Before, lr302After, lr302MoveDirty, lr302BeforeNanos, lr302AfterNanos, lr302CarryNanos, lr302Final, lr302FinalNanos atomic.Int64

'''
p=s.index('func (s *Store) reloadPacks()')
s=s[:p]+decl+s[p:]
fn('(s *Store) reloadPacks()', '\tst, err := s.loadPackStateRuns()', '''	lr302ReloadCalls.Add(1)
	st, err := s.loadPackStateRuns()''')
fn('loadPackInventoryAfter(', '\t// Lean open', '''	lr302OpenedIndexes.Add(int64(len(files)))
	inventoryStart := time.Now()
	defer func() { lr302InventoryNanos.Add(time.Since(inventoryStart).Nanoseconds()) }()
	// Lean open''')
fn('(s *Store) replacePacksToLive(', '\tc, err := s.carryLivePacks(doomed, live, dest, target, enc, res)', '''	carryStart := time.Now()
	c, err := s.carryLivePacks(doomed, live, dest, target, enc, res)
	lr302CarryNanos.Add(time.Since(carryStart).Nanoseconds())''')
fn('(s *Store) replacePacksToLive(', '\treturn s.reloadPacks()', '''	reloadStart := time.Now()
	err = s.reloadPacks()
	lr302After.Add(1)
	lr302AfterNanos.Add(time.Since(reloadStart).Nanoseconds())
	return err''')
fn('(s *Store) rebalance(', '\tvar pendingLive int64\n\tflush :=', '\tvar pendingLive int64\n\tmoved := false\n\tflush :=')
fn('(s *Store) rebalance(', '\tmoved := false\n\tfor _, step := range steps {','\tfor _, step := range steps {')
fn('(s *Store) rebalance(', '''		if err := s.reloadPacks(); err != nil {
			return err
		}
		cur := s.packSnap()''', '''		lr302Before.Add(1)
		if moved {
			lr302MoveDirty.Add(1)
		}
		reloadStart := time.Now()
		err := s.reloadPacks()
		lr302BeforeNanos.Add(time.Since(reloadStart).Nanoseconds())
		if err != nil {
			return err
		}
		cur := s.packSnap()''')
fn('(s *Store) rebalance(', """	if moved {
		if err := s.reloadPacks(); err != nil {
			return res, err
		}
	}""", """	if moved {
		start := time.Now()
		err := s.reloadPacks()
		lr302Final.Add(1)
		lr302FinalNanos.Add(time.Since(start).Nanoseconds())
		if err != nil {
			return res, err
		}
	}""")
pathlib.Path(sys.argv[2]).write_text(s)
