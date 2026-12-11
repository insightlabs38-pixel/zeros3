# MA1433: separate a graph-delta mark from incremental pack usage

The MA1426 snapshot-only transition reached a graph-delta mark but not a pack-usage delta. Those are distinct prerequisites. Instrument only the scratch graph candidate's actual usage fallback branches to explain why, leaving selection logic and verification unchanged. Reuse the duplicate-bearing fixture and verify its data on the diagnostic route. Do not call a successful diagnostic a qualified duplicate invalidator; if the iterator can validate a nonprimary transition it will report that separately.
