from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='if n, err := strconv.ParseInt(os.Getenv("ZEROS3_PLAN_CACHE"), 10, 64); err == nil && n >= 0 {'
assert s.count(old)==1
s=s.replace(old,'// As with other invalid environment overrides, retain the configured default\n\t// when the MiB value cannot be represented in the signed byte budget.\n\t'+old[:-2]+' && n <= math.MaxInt64>>20 {')
Path(sys.argv[2]).write_text(s)
