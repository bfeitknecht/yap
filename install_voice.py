import hashlib
import json
import os
import sys
from pathlib import Path
from tempfile import NamedTemporaryFile


def download(pack):
    from urllib.parse import urljoin
    from urllib.request import urlopen

    model = cache / (pack["model"] + pack["config"]) / Path(pack["path"]).name
    model.parent.mkdir(exist_ok=True)
    for suffix, key in [(".json", "config"), ("", "model")]:
        dest = Path(str(model) + suffix)
        if dest.exists():
            continue
        url = urljoin(os.environ["YAP_VOICE_URL"], pack["path"]) + suffix
        digest = hashlib.sha256()
        with (
            urlopen(url, timeout=30) as response,
            NamedTemporaryFile(dir=model.parent) as tmp,
        ):
            while chunk := response.read(1 << 20):
                digest.update(chunk)
                tmp.write(chunk)
            if digest.hexdigest() != pack[key]:
                raise ValueError(f"Invalid checksum for {dest.name}")
            tmp.flush()
            os.link(tmp.name, dest)
    return model


cache = (
    Path.home() / "Library/Caches"
    if sys.platform == "darwin"
    else Path(os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache")
) / "yap"
cache.mkdir(mode=0o700, parents=True, exist_ok=True)
packs = json.loads(Path("voice-packs.json").read_text())
code = sys.argv[1].lower()
if code not in packs:
    sys.exit(f"Unknown voice pack: {code}")
print(download(packs[code]))
