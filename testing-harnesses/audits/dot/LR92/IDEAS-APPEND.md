- The final native/independent fallback is the measured unit. A useful
  internal match or cheaper parse is not a storage improvement if
  ordinary DEFLATE already wins the stored-byte comparison.
- The holdout leaves room for long-distance correlations and unusual
  dictionaries, which were not tested. Try additional real high-entropy
  families only if a candidate materially improves setup/scan bounds.
- The small stock-native improvement in the synthetic periodic control
  does not justify positive detection by itself. Retain the negative
  endpoint, not just an illustrative worst case for the histogram.
