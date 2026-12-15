# MA4012: cumulative table is exact, but not a material large-CLR win

The [Roslyn 4.13.0](https://www.nuget.org/packages/Microsoft.CodeAnalysis.CSharp/4.13.0)
assembly is 7.07 MB and rebuilds from 9.39 MB in 2,472 actual
components (largest 28,709 B). Both MGS1 arms produced exact file
bytes and identical work budgets for this holdout and five native
small DEX/CLR fixtures, ordinary and race. The standalone 65,536-row
control proved the maximum second-index charge of 524,296 bytes.

Real Roslyn median allocation across five pairs was
266,131,544 → 266,111,048 bytes and 1,059,924 → 1,059,923 calls.
Timing was highly variable (3/5 wins; do not claim a time gain).
The smaller fixtures saved only 144–208 B of allocated memory.
Hold the offset tweak. The million allocations in one authentic
whole replay are a better target: MA4028 will attribute CLR and
DEX work before changing materialization or authentication.
