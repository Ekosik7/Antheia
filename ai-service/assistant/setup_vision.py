"""Install the pinned browser runtime and face landmark model locally."""
import base64
import hashlib
import io
import tarfile
import shutil
from pathlib import Path
from urllib.request import urlopen

VENDOR = Path(__file__).resolve().parent / 'site' / 'vendor'
VERSION = '0.10.22-rc.20250304'
PACKAGE = f'https://registry.npmjs.org/@mediapipe/tasks-vision/-/tasks-vision-{VERSION}.tgz'
MODEL = 'https://storage.googleapis.com/mediapipe-models/face_landmarker/face_landmarker/float16/1/face_landmarker.task'
PACKAGE_DIGEST = base64.b64decode('dElxVXMFGthshfIj+qAVm8KE2jmNo2p8oXFib8WzEjb7GNaX/ClWBc8UJfoSZwjEMVrdHJ4YUfa7P3ifl6MIWw==')
MODEL_DIGEST = bytes.fromhex('64184e229b263107bc2b804c6625db1341ff2bb731874b0bcc2fe6544e0bc9ff')


def download(url, digest, expected):
    with urlopen(url, timeout=90) as response:
        data = response.read()
    if digest(data).digest() != expected:
        raise ValueError(f'Unexpected checksum for {url}')
    return data


def main():
    package = download(PACKAGE, hashlib.sha512, PACKAGE_DIGEST)
    model = download(MODEL, hashlib.sha256, MODEL_DIGEST)
    (VENDOR / 'wasm').mkdir(parents=True, exist_ok=True)
    files = ['vision_bundle.mjs']
    for variant in ('vision_wasm_internal', 'vision_wasm_nosimd_internal'):
        files.extend([f'wasm/{variant}.js', f'wasm/{variant}.wasm'])
    with tarfile.open(fileobj=io.BytesIO(package), mode='r:gz') as archive:
        for name in files:
            with archive.extractfile('package/' + name) as source:
                (VENDOR / name).write_bytes(source.read())
    (VENDOR / 'face.task').write_bytes(model)
    public = VENDOR.parents[3] / 'frontend' / 'public'
    if public.is_dir():
        shutil.copytree(VENDOR, public / 'vision', dirs_exist_ok=True)
    print('MediaPipe is ready.')


if __name__ == '__main__':
    main()
