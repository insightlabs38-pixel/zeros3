import subprocess,sys
p,old_stream,old_inline=sys.argv[1:]
subprocess.run([sys.executable,'ma2249/generate.py',p,old_stream],check=True)
subprocess.run([sys.executable,'ma2259/generate.py',p,old_inline],check=True)
