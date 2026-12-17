"""Publish a separate, seeded demo through an HTTPS tunnel.

Default (`make demo-link`): Cloudflare Quick Tunnel, a temporary trycloudflare.com
address that changes whenever the tunnel restarts.
`--tailscale` (`make demo-server`): Tailscale Funnel, a permanent
https://<TS_HOSTNAME>.<tailnet>.ts.net address that survives restarts and reboots.
"""
import base64
import http.client
import json
import os
import pathlib
import re
import secrets
import subprocess
import sys
import time
import urllib.parse
import urllib.request

root = pathlib.Path(__file__).resolve().parents[1]
state = root / '.cache/public-demo'
state.mkdir(parents=True, exist_ok=True)
env_path = state / '.env'
use_tailscale = '--tailscale' in sys.argv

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

compose = ['docker','compose','--project-name','safar-public-demo','--env-file',str(env_path),
           '-f',str(root/'deploy/public-demo.compose.yml'),'--profile','tailscale']
def run(*args): subprocess.run(compose+list(args),cwd=root,check=True)

if '--stop' in sys.argv:
    run('down')
    print('Public demo stopped. Demo volumes preserved.')
    raise SystemExit(0)

def tailscale(*args):
    """Run the tailscale CLI inside the container and parse its JSON output."""
    result = subprocess.run(compose+['exec','-T','tailscale','tailscale',*args],cwd=root,capture_output=True,text=True)
    if result.returncode != 0:
        return None
    try:
        return json.loads(result.stdout or 'null')
    except ValueError:
        return None

def tailscale_url():
    """Start the Funnel node and return its permanent https://<host>.<tailnet>.ts.net address."""
    run('rm','--stop','--force','tunnel')
    run('up','-d','postgres','minio','gateway','tailscale')
    status = None
    deadline = time.monotonic()+120
    while time.monotonic()<deadline:
        status = tailscale('status','--json')
        if status and status.get('BackendState')=='Running' and (status.get('Self') or {}).get('DNSName'):
            break
        time.sleep(2)
    else:
        backend = (status or {}).get('BackendState','not started')
        raise SystemExit(f'Tailscale is not logged in (state: {backend}). On the first start pass an auth key: '
                         'TS_AUTHKEY=tskey-auth-... make demo-server. '
                         'Logs: docker compose -p safar-public-demo logs tailscale')
    host = status['Self']['DNSName'].rstrip('.')
    if host not in (status.get('CertDomains') or []):
        raise SystemExit('HTTPS certificates are off for this tailnet. Tailscale admin console → DNS → '
                         'HTTPS Certificates → Enable, then run the same command again.')
    if 'funnel' not in ((status.get('Self') or {}).get('CapMap') or {}):
        raise SystemExit('Funnel is not allowed for this device. Tailscale admin console → Access controls → '
                         'Funnel → Add Funnel to policy, then run the same command again.')
    def applied():
        config = tailscale('serve','status','--json') or {}
        return bool((config.get('AllowFunnel') or {}).get(host+':443'))
    if not applied():
        # The container applies serve.json on start: restart it after tailnet settings change.
        run('restart','tailscale')
        deadline = time.monotonic()+90
        while time.monotonic()<deadline and not applied():
            time.sleep(2)
        if not applied():
            raise SystemExit('Funnel config was not applied. Logs: docker compose -p safar-public-demo logs tailscale')
    return 'https://'+host

def quick_tunnel_url():
    """Start a Cloudflare Quick Tunnel and return its temporary trycloudflare.com address."""
    run('rm','--stop','--force','tailscale')
    run('up','-d','postgres','minio','gateway','tunnel')
    deadline = time.monotonic()+90
    while time.monotonic()<deadline:
        logs = subprocess.run(compose+['logs','--no-color','tunnel'],cwd=root,capture_output=True,text=True,check=True)
        found = re.findall(r'https://[a-z0-9-]+\.trycloudflare\.com',logs.stdout+logs.stderr)
        if found:
            return found[-1]
        time.sleep(1)
    raise SystemExit('Tunnel did not return a URL. Inspect: docker compose … logs tunnel')

print('Building the isolated demo API and gateway…',flush=True)
run('build','api','gateway')
public = tailscale_url() if use_tailscale else quick_tunnel_url()
values['WEB_ORIGIN'] = public
values['S3_PUBLIC_ENDPOINT'] = urllib.parse.urlsplit(public).netloc
save_env(values)
(state/'url.txt').write_text(public+'\n')
print('Starting the demo app with its HTTPS origin…',flush=True)
run('up','-d','api','worker','web')
run('run','--rm','api','/app/seed')
if use_tailscale:
    print('Waiting for '+public+' to answer: a new Funnel address can take up to 10 minutes to appear in DNS…',flush=True)
deadline = time.monotonic()+(600 if use_tailscale else 90)
last = ''
while time.monotonic()<deadline:
    try:
        with urllib.request.urlopen(public+'/api/health',timeout=10) as response:
            if response.status==200:
                print(('Permanent demo URL: ' if use_tailscale else 'Demo URL: ')+public+'/ru',flush=True)
                raise SystemExit(0)
    except (OSError,http.client.HTTPException) as error:
        last = str(error)
    time.sleep(2 if not use_tailscale else 5)
raise SystemExit('The public address is not reachable yet: '+last)
