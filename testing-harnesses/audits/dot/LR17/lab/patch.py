#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
plan=Path('lr17_plan.go').read_text()
radix=plan[plan.index('func lr17UintLess('):plan.index('func lr17Indirect(')]
x=radix.index('func lr17Compact(')
y=radix.index('// The first reorder',x)
radix=radix[:x]+radix[y:]
guard=Path('lr17_guard.go').read_text().split('// Don\'t charge large genuine inventories',1)[1]
guard="// Don't charge large genuine inventories"+guard
radix=(radix+guard).replace('lr17UintLess','bundleChunkWordCompare').replace('lr17Radix','bundleChunkRadix').replace('lr17Guard','orderBundleExportChunks').replace('lr17Less','bundleChunkLexCompare')
anchor='func planBundleChunks(descs []bundleChunkDesc) ([]bundleChunkDesc, error) {\n\tslices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })\n'
assert a.count(anchor)==1
a=a.replace(anchor,'''func planBundleChunks(descs []bundleChunkDesc) ([]bundleChunkDesc, error) {
 slices.SortFunc(descs,bundleChunkLexCompare)
 return compactOrderedBundleChunks(descs)
}
func bundleChunkLexCompare(a,b bundleChunkDesc) int {return bytes.Compare(a.sha[:],b.sha[:])}

'''+radix+'''// The detached export planner owns its scratch and has already verified each
// manifest. Full parser sorting diagnostics continue using the stock sort.
func planBundleExportChunks(descs []bundleChunkDesc) ([]bundleChunkDesc,error) {
 orderBundleExportChunks(descs)
 return compactOrderedBundleChunks(descs)
}
func compactOrderedBundleChunks(descs []bundleChunkDesc) ([]bundleChunkDesc,error) {
''')
a=a.replace('if sp.plan, err = planBundleChunks(sp.plan); err != nil {','if sp.plan, err = planBundleExportChunks(sp.plan); err != nil {')
Path(sys.argv[2]).write_text(a)
