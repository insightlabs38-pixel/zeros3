# MA797: Same descriptor for seal SHA and index — HOLD

Exact MA790 baseline. Hold the same immutable file descriptor across unchanged full nested digest checks and index parsing. Full checkpoint-free replay matched every native sealed/raw fixture. No direct format or byte changes.

Against stock, with 32 small segments CPU was 1.055× and allocated bytes 0.999×; with eight, CPU 1.109× and bytes 0.999×. Neither reaches a meaningful full-path win even though a second descriptor open is removed. Single large and unsealed controls confirm the scope. No candidate. This closes the measured seal opener tuning contrast; the selected MA790 scratch cap remains independent.
