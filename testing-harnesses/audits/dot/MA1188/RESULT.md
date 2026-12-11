# MA1188: right-sizing saves isolated memory, not a selected rewrite

Same checked records, SHA/body, early callback result and existing move
behavior. Native 32/256-pack move arms and raw/DEFLATE verification
controls all passed. 54 signed range checks and deep checks on applied
stores. Two alternatives: exact maxima from validated index, or lazy
bounded growth. Neither weakens proof.

| Scope | Exact maxima allocated ratio | Lazy growth allocated ratio |
|---|---:|---:|
| Tiny raw verify | 0.547× | 0.552× |
| Tiny DEFLATE verify | 0.144× | 0.175× |
| Wide raw verify | 1.000× | 1.133× |
| Wide DEFLATE verify | 0.847× | 0.972× |
| 32-pack applied move | 0.955× | 1.015× |
| 256-pack applied move | 0.890× | 0.899× |

The raw wide control rules out blanket lazy growth. Combined CPU
was noisy: at 256 packs both alternatives crossed parity and the
exact-maxima median was slower on three measured pairs. Do not promote
a verifier-wide sizing rewrite. A separate narrow test reuses fixed
buffers on the serial CLI path without paying an extra index traversal.
