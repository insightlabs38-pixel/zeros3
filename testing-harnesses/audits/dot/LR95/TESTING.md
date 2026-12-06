# LR95 qualification

- 300 repeated shaped native primary/same-range cases and 60 shaped
  separated-copy cases with per-request byte accounting. Published
  the compact copy-geometry reject case too.
- Both harnesses passed race detection (5.036 s). No engine code
  changed from MA157, so no claim that a hedging implementation was
  qualified for production.
- Copy paths used genuine codec-7 native dictionaries and proved the
  native stream digest plus resolved original dictionary digest.
- Model scenarios are synthetic and distinguish common from private
  latency; no use of real cloud accounts or measured fleet tails.
