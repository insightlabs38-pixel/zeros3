"""Freeze the exact stock accounting routine in a test-only comparison."""
import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
start=s.index('func packUsagesForState(')
end=s.index('\n// PackSummary',start)
pathlib.Path(sys.argv[2]).write_text("package main\nimport \"slices\"\n\n"+s[start:end].replace("func packUsagesForState(", "func lr25Reference("))
