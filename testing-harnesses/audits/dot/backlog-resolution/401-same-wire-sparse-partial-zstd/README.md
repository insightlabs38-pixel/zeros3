# 401: DF107/DF112 same-wire sparse partial Zstandard replay reference

Exact DF151 owner engine blob 41fabe8c60e7769a411d3dde0321347790e42840, owner revision 3286e72a1c89402384bf8287989873c138621f45. Independent held research, no native change or consolidation.

Native model-head direct equivalence across four span lengths and three absolute positions (including 32-bit wrap). Actual existing source-4096.zst with 2020 native segments, 24 short ranges and six long controls: identical bytes, allocated 455621200→359414336 (−21.1%); 16 sparse admissions, two expansions. Three rotated walls 242/285/197ms versus 199/227/238ms, mixed. Small source-race-1024 control eight ranges, exact, 213011632→204885184 allocated, noisy slower timings. Earlier source-default panel also exact on completed family; original small fixture selection failed coverage, corrected explicitly. No default change: need sustained varied corpus, peak RSS and latency holdout. Existing exact clone and model tests included.

Reproduce included Go test source alongside exact owner engine, Go1.27, GOMAXPROCS=2, fixture root ZEROS3_BACKLOG_251_ROOT. Consult included logs for individual test name and results.
