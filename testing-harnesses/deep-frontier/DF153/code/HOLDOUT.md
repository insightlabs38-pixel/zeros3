# DF153 held-out set (fixed before any fetch; read once, after the engine is frozen)

- Families: `holdout.tsv`, fetched by DF127's fetch127.py. Four release histories of scripts, two JSON catalogues, one native addon, and
  wheels as the control without overlap between versions' stored bytes.
- Life cycles: DF129's lab with DF138's additions, scenario `append` (keep all), and `slide` with 3 kept; three interleaved rounds of pin, new and
  pin again (A/A). Measured: CPU of the epochs, plans of every epoch, end size, peak RSS of the process.
- Rules: plans, forms and store sizes must equal the pin's in every epoch. A family whose CPU rises above the A/A spread is reported as a loss.
- Proofs: every delta record of the finished stores is proved alone and as a batch by both engines.
- Development families: MDN browser data, OUI, Vue (48 and 12 versions), Next.js, Rollup's addon.
