from pathlib import Path
import shutil
p=Path(__file__).parent;root=p/'mixed-v3'
if root.exists():shutil.rmtree(root)
shutil.copytree(p.parent/'2105/v3',root)
shutil.copytree(p.parent/'2095/weather/weather-plain',root/'plain-known')
