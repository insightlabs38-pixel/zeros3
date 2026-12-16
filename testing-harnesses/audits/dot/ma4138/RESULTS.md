# MA4138: exact CLR method-body duplicates do not pay for an ID lane

Four verified official inert NuGet DLLs. Previous MA4108's zero shared
offsets did not imply unique bytes. At whole-file-sized pooling,
identical body content represents 0.9–2.5% of original method bytes
despite several thousand repeated small methods. Serial group
DEFLATE already benefits from much of this locality.

| DLL | Parsed methods | Exact duplicate raw body B | Ordinary compressed method stream | Pooled compressed lanes and IDs |
|---|---:|---:|---:|---:|
| CodeAnalysis Common | 17,237 | 20,926 | 374,419 B | 415,062 B |
| Newtonsoft.Json | 4,064 | 2,596 | 115,853 B | 126,240 B |
| System.Text.Json | 4,125 | 3,811 | 86,437 B | 96,055 B |
| Roslyn CSharp | 40,910 | 48,564 | 997,208 B | 1,099,975 B |

At 64/256 KiB, pooling still lost in all four. Every parsed method's
raw bytes rebuilt from the descriptor and ID stream; no excluded
overlaps, opaque bodies or shared offsets on these specific inputs.
This is method-lane accounting only, not the full current CLR pack
format, serving performance or executable behavior. Do not promote
raw pooling. [MA4158](../ma4158/PLAN.md) separates metadata operands
and requires a win over split-without-pooling before reconsideration.
