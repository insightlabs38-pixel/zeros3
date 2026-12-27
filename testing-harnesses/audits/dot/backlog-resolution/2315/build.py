from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) AuthorityRevertAll(');j=s.index('\n// authLowerFloor',i)
old=s[i:j]
a=old.index('\torder := slices.Collect(maps.Keys(depth))')
b=old.index('\tlowered, err := s.authLowerFloor()',a)
new=old[:a]+'''    // authFiles returns sorted identifiers. Retain the already validated
    // membership map for materialization and encode its depth in one byte
    // per identifier, instead of allocating and sorting another ID slice.
    // Use maxDepth from the actual loaded values, preserving the original
    // depth ordering even if the supported record range grows.
    levels := make([]uint16, len(files))
    var maxLevel uint16
    for i, sha := range files {
        if i > 0 && sha == files[i-1] { continue }
        if d, ok := depth[sha]; ok {
            level := uint16(d)+1
            levels[i] = level
            maxLevel = max(maxLevel, level)
        }
    }
    for level := maxLevel; level > 0; level-- {
        for i, sha := range files {
            if levels[i] != level { continue }
            if err := s.authRetire(sha); err != nil { return rep, err }
            rep.Retired++
        }
    }
'''+old[b:]
# Validated byte depths currently <=4; uint16 preserves even the complete byte
# domain, including hypothetical future depth255, without overflow.
new=new.replace('one byte','two bytes')
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"cmp";"fmt";"maps";"slices")\n'+old.replace('AuthorityRevertAll(', 'stockAuthorityRevertAll2315(',1))
