import base64
import pathlib
import secrets

root = pathlib.Path(__file__).resolve().parents[1]
target = root / '.env'
if target.exists():
    print('.env already exists; preserved.')
else:
    text = (root / '.env.example').read_text()
    text = text.replace('replace-with-a-random-password', secrets.token_hex(24))
    text = text.replace('generate-with-make-init', base64.b64encode(secrets.token_bytes(32)).decode())
    target.write_text(text)
    target.chmod(0o600)
    print('Created local .env with random secrets. Do not commit or share this file.')
