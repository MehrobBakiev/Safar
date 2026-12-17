"""Publish a separate, seeded demo through an unauthenticated temporary HTTPS tunnel."""
import base64
import os
import pathlib
import re
import secrets
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

root = pathlib.Path(__file__).resolve().parents[1]
state = root / '.cache/public-demo'
state.mkdir(parents=True, exist_ok=True)
env_path = state / '.env'

def save_env(values):
    descriptor = os.open(env_path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(descriptor, 'w') as stream:
        stream.write(''.join(f'{key}={value}\n' for key,value in values.items()))
    env_path.chmod(0o600)

if env_path.exists():
    values = dict(line.split('=',1) for line in env_path.read_text().splitlines() if '=' in line)
else:
    password = secrets.token_hex(24)
    values = {
        'POSTGRES_USER':'safar_demo', 'POSTGRES_PASSWORD':password, 'POSTGRES_DB':'safar_demo',
        'DATABASE_URL':f'postgres://safar_demo:{password}@postgres:5432/safar_demo?sslmode=disable',
        'API_ADDR':':8080', 'WEB_ORIGIN':'https://demo.invalid', 'COOKIE_SECURE':'true',
        'MASTER_KEY':base64.b64encode(secrets.token_bytes(32)).decode(),
        'S3_ENDPOINT':'minio:9000', 'S3_PUBLIC_ENDPOINT':'demo.invalid',
        'S3_USE_SSL':'false', 'S3_PUBLIC_USE_SSL':'true',
        'S3_ACCESS_KEY':'safar-demo', 'S3_SECRET_KEY':secrets.token_hex(24), 'S3_BUCKET':'safar-private',
        'STORAGE_SSE':'false', 'MAX_UPLOAD_BYTES':'10485760', 'TRANSLATOR':'demo',
        'PAYMENTS':'disabled', 'NOTIFIER_EMAIL':'log', 'DEMO_DISABLE_STAFF_2FA':'true', 'AV_ENABLED':'false',
    }
    save_env(values)

compose = ['docker','compose','--project-name','safar-public-demo','--env-file',str(env_path),'-f',str(root/'deploy/public-demo.compose.yml')]
def run(*args): subprocess.run(compose+list(args),cwd=root,check=True)

if '--stop' in sys.argv:
    run('down')
    print('Temporary demo stopped. Demo volumes preserved.')
    raise SystemExit(0)

print('Building the isolated demo API and gateway…',flush=True)
run('build','api','gateway')
run('up','-d','postgres','minio','gateway','tunnel')
deadline = time.monotonic()+90
public = None
while time.monotonic()<deadline:
    logs = subprocess.run(compose+['logs','--no-color','tunnel'],cwd=root,capture_output=True,text=True,check=True)
    found = re.findall(r'https://[a-z0-9-]+\.trycloudflare\.com',logs.stdout+logs.stderr)
    if found:
        public = found[-1]
        break
    time.sleep(1)
if not public:
    raise SystemExit('Tunnel did not return a URL. Inspect: docker compose … logs tunnel')
values['WEB_ORIGIN'] = public
values['S3_PUBLIC_ENDPOINT'] = urllib.parse.urlsplit(public).netloc
save_env(values)
(state/'url.txt').write_text(public+'\n')
print('Starting the demo app with its HTTPS origin…',flush=True)
run('up','-d','api','worker','web')
run('run','--rm','api','/app/seed')
deadline = time.monotonic()+90
last = ''
while time.monotonic()<deadline:
    try:
        with urllib.request.urlopen(public+'/api/health',timeout=10) as response:
            if response.status==200:
                print('Demo URL: '+public+'/ru',flush=True)
                raise SystemExit(0)
    except (urllib.error.URLError,TimeoutError) as error:
        last = str(error)
    time.sleep(2)
raise SystemExit('The tunnel is not reachable yet: '+last)
