# MA1089: larger actual producer stripe follow-up (staged)

Re-encode two controlled row-group workloads and an independent wide numeric holdout using pinned PyArrow 22.0.0/numpy 2.3.5. Public Apache fixture parity passed previously in MA1080, but the pure stride benchmark was only an upper bound. Compare stock, width specialization, single V2 join and both, through the same real encoder and verified replay. Keep ordered leaf and recipe hashes, logical-page coverage, exact reconstruction, page-fetch statistics, same-input controls and process CPU.

To regenerate: download the pinned Linux CPython 3.12 wheel from PyPI, verify `raw/wheel-pins.txt`, install into an isolated target and run `make_fixtures.py` with that target on PYTHONPATH from the arranged audit work tree. The wide input is the MA863 fixture, not a new data contract. Verify `raw/input-pins.txt`; no Python is needed to run ZeroS3 itself.
