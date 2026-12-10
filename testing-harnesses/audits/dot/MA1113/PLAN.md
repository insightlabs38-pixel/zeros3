# MA1113: shared cache pressure across native Parquet and SST (staged)

Once both clean candidates pass, compare same-cache modes for neither, Parquet-only, SST-only and both on six actual structured objects including two wide tables of each kind. Test the existing serving budget at 4, 8 and 12 MiB, with signed parity, retained charges by kind, unchanged controls and deep verification. No experiment may alter shared eviction or assume the individual wins add.
