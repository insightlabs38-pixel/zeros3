# MA2611: charge the entire Verify context for retained decoded frames

MA2606 measured 12.68 MB of retained accounting against 4.46 MB
admitted on an ordinary API-ingested 2 MiB fragment-edited delta.
Actual operation arrays can exceed decoded object bytes, and base
bodies may keep separate arrays. Enforce the existing frame part
of the proof budget across the context. Evict only from the same
body; if space belongs to other bodies, use the frame transiently.
This intentionally caps retained program accounting, not every
short-lived decode allocation or RSS. Leave serving and planning
caches unchanged. Require exact digest/issues, bound every held
frame, and measure redecodes before recommending any default.

All 108 interleaved body-proof lanes and three focused and
three race groups passed, including real damaged dependencies.
The worst MA2606 case went from 12,681,164 to 4,252,679
tracked bytes (4,456,448 admitted); every other capped value
also fit its tracked admission. The dense cohort kept 64
program decodes across both stock arms and the cap; the other
cohorts also retained 75/384 decodes respectively. The timing
ranges did not show a penalty on these fixtures. The patch is
an add-on atop the exact MA2605 lifetime correction, not a
global cache or a claim about peak RSS. MA2616 targets that.
