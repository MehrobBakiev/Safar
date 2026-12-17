"""Run Go against the isolated verification infrastructure; never print secrets."""
import os
import pathlib
import subprocess
import sys
from urllib.parse import urlsplit, urlunsplit
root = pathlib.Path(__file__).resolve().parents[1]
environment = dict(os.environ)
for line in (root / '.env').read_text().splitlines():
    if line and not line.startswith('#') and '=' in line:
        key, value = line.split('=', 1)
        environment[key] = value
url = urlsplit(environment['DATABASE_URL'])
port = os.environ.get('LOCAL_PG_PORT', '55432')
environment['DATABASE_URL'] = urlunsplit(url._replace(netloc=url.netloc.replace('@postgres:5432', '@localhost:' + port)))
environment['S3_ENDPOINT'] = 'localhost:9000'
environment['API_INTERNAL_URL'] = 'http://localhost:8080'
environment['GOPATH'] = str(root / '.cache/go')
environment['GOCACHE'] = str(root / '.cache/go-build')
environment['GOTOOLCHAIN'] = 'go1.27.4'
command = sys.argv[1] if len(sys.argv) > 1 else 'api'
if command == 'test':
    environment['TEST_DATABASE_URL'] = environment['DATABASE_URL']
    args = ['go', 'test', './...', '-count=1']
else:
    args = ['go', 'run', './cmd/' + command]
raise SystemExit(subprocess.call(args, cwd=root / 'backend', env=environment))
