import os
import pathlib
import zipfile

root = pathlib.Path(__file__).resolve().parents[1]
out = root / 'safar.zip'
skip = {'.git', '.agents', '.aws', '.codex', '.cache', 'node_modules', '.next',
        'test-results', 'playwright-report', '__pycache__', 'coverage'}
for required in ['README.md', 'docs/STATUS.md', 'docs/VALIDATION.md',
                 'backend/api/openapi.yaml', 'frontend/lib/api/schema.ts']:
    if not (root / required).is_file():
        raise SystemExit('Missing required artifact: ' + required)

with zipfile.ZipFile(out, 'w', zipfile.ZIP_DEFLATED) as archive:
    for directory, directories, files in os.walk(root, followlinks=False):
        directories[:] = sorted(d for d in directories if d not in skip
                                 and not (pathlib.Path(directory) / d).is_symlink())
        for name in sorted(files):
            file = pathlib.Path(directory) / name
            if file == out or file.is_symlink() or name.endswith(('.tsbuildinfo', '.log', '.zip')):
                continue
            if name.startswith('.env') and name != '.env.example':
                continue
            archive.write(file, 'safar/' + str(file.relative_to(root)))
print(f'{out} · {out.stat().st_size:,} bytes')
