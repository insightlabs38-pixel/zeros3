from pathlib import Path
import shutil
import sys
shutil.copyfile(Path(sys.argv[1]),Path(sys.argv[2]))
