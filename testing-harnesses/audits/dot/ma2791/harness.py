from pathlib import Path
import sys
for tag,src,dst in zip(("tiny","wide"),sys.argv[1::2],sys.argv[2::2]):
    s=Path(src).read_text()
    if tag=="tiny":
        a=s.index("func TestMA2784BuildSignedPackedFixture")
        b=s.index("func TestMA2784SignedPackedSelections",a)
        s=s[:a]+s[b:]
        for z in ('"crypto/md5"','"crypto/sha256"','"os/exec"'):
            s=s.replace('	'+z+'\n','')
        s=s.replace("TestMA2784SignedPackedSelections","TestMA2791Tiny")
        a=s.index('	if s.ccache.enabled()')
        b=s.index('	s.SetAuthorityCache',a)
        s=s[:a]+s[b:]
        s=s.replace('var wall, cpu time.Duration','for phase:=0;phase<3;phase++ {\n\tvar wall, cpu time.Duration')
        s=s.replace('win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()', 'jobs := ma2791Jobs.Load()')
        a=s.index('	levels, windows :=')
        s=s[:a]+'''
	t.Logf("MA2791 shape=tiny arm=%s budget=%s pair=%s phase=%d requests=%d bytes=%d jobs=%d trace=%t wall=%d cpu=%d alloc=%d",os.Getenv("MA2791_PREFETCH"),os.Getenv("ZEROS3_CHUNK_CACHE_MIB"),os.Getenv("MA2791_PAIR"),phase,rounds,check,ma2791Jobs.Load()-jobs,ma2791PrefetchTrace,wall.Nanoseconds(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
	}
}
'''
    else:
        a=s.index('func TestMA2788SeedWide')
        b=s.index('func TestMA2788WideSigned',a)
        s=s[:a]+s[b:]
        for z in ('"crypto/md5"','"crypto/sha256"'):
            s=s.replace('	'+z+'\n','')
        s=s.replace("TestMA2788WideSigned","TestMA2791Wide")
        s=s.replace("hits := s.ccache.stats().Hits","jobs := ma2791Jobs.Load()")
        s=s.replace("r0 := s.LocatorStats().RowsRead\n","")
        a=s.index('		hitNow :=')
        s=s[:a]+'''
		j := ma2791Jobs.Load()
		t.Logf("MA2791 shape=wide arm=%s budget=%s pair=%s phase=%d requests=%d bytes=%d jobs=%d trace=%t wall=%d cpu=%d alloc=%d",os.Getenv("MA2791_PREFETCH"),os.Getenv("ZEROS3_CHUNK_CACHE_MIB"),os.Getenv("MA2791_PAIR"),phase,rounds,n,j-jobs,ma2791PrefetchTrace,wall.Nanoseconds(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
		jobs=j
	}
}
'''
    Path(dst).write_text(s)
