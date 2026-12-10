from pathlib import Path
p=Path(__file__).resolve().parent
old=(p.parent/'ma954/generate.py').read_text()
a='mode&1!=0&&j==i+1&&last.kind==zipSegStored&&n<=64<<10'
assert old.count(a)==1
exec(old.replace('ma954','ma966').replace(a,'mode&1!=0&&j==i+1&&last.kind==zipSegStored&&last.plainLen>=256<<10&&n<=1<<20'))
q=(p.parent/'ma954/src/ma954_test.go').read_text().replace('MA954','MA966').replace('ma954','ma966')
a='{"header-to-stored", stored[0].out - 23, 4096}'
assert q.count(a)==1
q=q.replace(a, '''{"stored-64k",stored[1].out+31,min(64<<10,stored[1].outLen-31)},
    {"stored-512k",stored[1].out+41,min(512<<10,stored[1].outLen-41)},
    '''+a)
q=q.replace('[]int{0, 2}', '[]int{2, 3}').replace('arm := 2 * ((round + j) % 2)', 'arm := 2 + (round+j)%2')
assert 'arm := 2 +' in q
(p/'src/ma966_test.go').write_text(q)
