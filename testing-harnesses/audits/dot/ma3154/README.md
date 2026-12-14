# MA3154 · Current owner port, entirely protected prune rows

With an explicit keep-last bound, the plan-only path can count a validated persisted history without allocating its decoded version rows if every version is protected. Single-key, overlay, age-only and eligible rows use the original path; any fast-parser refusal falls back to the existing decoder.

324 exact release plan comparisons passed in each of normal and race tests, including sorted mixed rows, no matches, all eligible, all protected and the age-only control. Decoder controls and existing retention/journal regressions also passed. In the paired normal replay, the 287-version all-protected lane used 736 instead of 142,656 allocated bytes; mixed lanes used about 28% and 59% less. All-eligible and age-only differed by under 0.05%. No prune was applied, and no storage reclamation or CPU improvement is claimed.

This is a current replay, not a sealed patch. Keep parser fallback and plan accounting identical on any later port.
