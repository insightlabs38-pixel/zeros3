# F35 frozen cells and arms (FROZEN.md sections 3 and 4).
MIXI = "get_range:20,get_small:35,head:5,list:5,put_small:25,put_med:9,ingest:1"
CELLS = {
    "S1": dict(MIX="put_small:8,put_med:2", RATE=500),
    "S2": dict(MIX=MIXI, RATE=600, LGX="-ingest-mib 16"),
    "S3": dict(MIX=MIXI, RATE=800, LGX="-ingest-mib 16"),
    "S4": dict(MIX=MIXI, RATE=600, LGX="-ingest-mib 16", BG="maint"),
    "S5": dict(MIX="put_med:1", RATE=60),
    "S6": dict(MIX="put_small:1", RATE=2000),
    "S7": dict(MIX="put_small:8,put_med:2", RATE=500, DEV="F35_LAB_FLUSH_US=2000"),
    "S8": dict(MIX="put_med:1", RATE=60, DEV="F35_LAB_FLUSH_US=2000"),
    # held-out (run only after the composite is fixed)
    "H1": dict(MIX="get_small:40,get_range:10,head:5,put_tiny:20,put_small:15,put_med:8,put_big:2", RATE=500, LGX="-big-mib 24 -dupfrac 0.3", BG="maint", SEED=77),
    "H2": dict(MIX="put_small:8,put_med:2", RATE=450, DEV="F35_LAB_FLUSH_US=2000", SEED=78),
    "H3": dict(MIX="put_small:8,put_med:2", RATE=500, SEED=79, FIX="/home/user/f35/fix/F0"),
}
ARMS = {
    "B": "",
    "C1": "ZEROS3_INGEST_ABLATE=nopipe",
    "C2": "ZEROS3_SEGMENT_MAX_KIB=4097",
    "P1": "ZEROS3_BULK_ADMISSION=on",
    "P2": "ZEROS3_BULK_YIELD=on",
}
