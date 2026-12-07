import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
a=s.index('type verifiedReplayRevision struct')
b=s.index('type verifiedReplayFlight struct',a)
c=s.index('const verifiedBodyMaxEntries')
d=s.index('// verifiedReplayTier is opt-in',c)
pathlib.Path(sys.argv[2]).write_text('package main\nimport("sync";"slices";"io")\nconst repStreamPiece=65536\n'+s[a:b]+s[c:d])
