#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))')
j=s.index('for _, family := range []string',i)
k=s.index('var steps []int',j)
l=s.index('originals := map[ncNumcoreID]',k)
b.write_text('package main\nimport("crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"os";"path/filepath";"slices";"testing")\n'
             +'func ma4254Fixtures(t *testing.T,dir,family string)([][]byte,int){\n'
             +s[i:j]+s[k:l]+'return versions,headerLen\n}\n')
