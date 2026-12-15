from pathlib import Path
s=Path('ma3494/ma3494_test.go').read_text()
s=s.replace('MA3494','MA3500').replace('[]int{64, 4096}','[]int{256, 1024, 2048}')
s=s.replace('rounds, heads, lists, puts := 4, 128, 16, 16','rounds, heads, lists, puts := 8, 128, 16, 16')
s=s.replace('[][4]int{{0, 1, 3, 2}, {1, 2, 0, 3}, {2, 3, 1, 0}, {3, 0, 2, 1}}','[][4]int{{0,1,3,2},{1,2,0,3},{2,3,1,0},{3,0,2,1},{1,0,2,3},{2,1,3,0},{3,2,0,1},{0,3,1,2}}')
assert '[]int{256, 1024, 2048}' in s and 'puts := 8' in s and '0,3,1,2' in s
Path('ma3500/ma3500_test.go').write_text(s)
