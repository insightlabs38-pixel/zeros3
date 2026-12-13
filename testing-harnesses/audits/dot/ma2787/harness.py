from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func TestMA2784BuildSignedPackedFixture')
b=s.index('func TestMA2784SignedPackedSelections',a)
s=s[:a]+s[b:]
for z in ('"crypto/md5"','"crypto/sha256"','"os/exec"'):
    s=s.replace('	'+z+'\n','')
s=s.replace('TestMA2784SignedPackedSelections','TestMA2787SignedBodyCache')
a=s.index('	if s.ccache.enabled()')
b=s.index('	s.SetAuthorityCache',a)
s=s[:a]+s[b:]
s=s.replace('var wall, cpu time.Duration','const phases = 6\n\tfor phase := 0; phase < phases; phase++ {\n\tvar wall, cpu time.Duration')
s=s.replace('win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()', 'win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()\n\tc0 := s.ccache.stats()')
a=s.index('	if ma2783Count && authPackWindows')
s=s[:a]+'''	c1 := s.ccache.stats()
	t.Logf("MA2787 budget=%s phase=%d count=%t requests=%d result_bytes=%d levels=%d windows=%d cache_hits=%d cache_misses=%d wall=%d cpu=%d alloc=%d",
		os.Getenv("ZEROS3_CHUNK_CACHE_MIB"), phase, ma2783Count, rounds, check, levels, windows, c1.Hits-c0.Hits, c1.Misses-c0.Misses, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}
'''
Path(dst).write_text(s)
