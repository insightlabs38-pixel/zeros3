# Source with a campaign scratch root in $d.
a="$d/lr67/tmp/reacquire"
new="$d/lr71/tmp/inputs"
arch="$d/lr71/tmp/arch-inputs"
export MA116_INPUTS="$a/original/*.dll:$a/holdout/*.dll:$d/lr70/tmp/inputs/*.dll:$new/*.dll:$arch/*.dll"
export MA121_BENCH="$a/original/Newtonsoft.Json-13.0.4.dll:$a/holdout/Microsoft.CodeAnalysis.Common-4.14.0.dll:$new/System.Private.CoreLib-R2R-10.0.4.dll:$arch/System.Linq-R2Rarm64-10.0.4.dll"
