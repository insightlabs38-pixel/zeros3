"""One foreground process. Include setup, exit and all Go threads."""
import subprocess,resource,sys
subprocess.run(sys.argv[1:],check=True)
u=resource.getrusage(resource.RUSAGE_CHILDREN)
print('process',*(f'{k}={getattr(u,"ru_"+k)}' for k in
      'utime stime maxrss minflt majflt inblock oublock nvcsw nivcsw'.split()))
