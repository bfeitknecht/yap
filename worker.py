import hashlib
import json
import os
import socket
import wave
from functools import cache, lru_cache
from pathlib import Path
from tempfile import NamedTemporaryFile


@cache
def translation():
    import ctranslate2
    import sentencepiece

    root = Path(os.environ["YAP_TRANSLATION"])
    sp = sentencepiece.SentencePieceProcessor(
        model_file=str(root / "sentencepiece.bpe.model")
    )
    languages = {
        t
        for t in json.loads((root / "shared_vocabulary.json").read_text())
        if t.startswith("__")
    }
    return ctranslate2.Translator(str(root), intra_threads=4), sp, languages


def translate(text, target):
    import py3langid

    model, sp, languages = translation()
    source = py3langid.classify(text)[0]
    for code in (target, source):
        if f"__{code}__" not in languages:
            raise ValueError(f"Offline translation does not support {code}")
    if source == target:
        return text
    tokens = sp.encode(text, out_type=str)
    parts = []
    for i in range(0, len(tokens), 400):
        inputs = [f"__{source}__", *tokens[i : i + 400], "</s>"]
        result = model.translate_batch(
            [inputs],
            target_prefix=[[f"__{target}__"]],
            beam_size=3,
            max_decoding_length=1024,
        )[0]
        output = result.hypotheses[0][1:]
        if not output or len(output) >= 1023:
            raise ValueError("Incomplete translation. Use shorter lines.")
        parts.append(sp.decode(output))
    return " ".join(parts)


def download(pack):
    from urllib.request import urlopen

    model = Path(pack["Model"] + pack["Config"]) / Path(pack["Path"]).name
    model.parent.mkdir(exist_ok=True)
    for suffix, key in [(".json", "Config"), ("", "Model")]:
        dest = Path(str(model) + suffix)
        if dest.exists():
            continue
        url = os.environ["YAP_VOICE_URL"] + pack["Path"] + suffix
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


@lru_cache(maxsize=2)
def voice(path):
    from piper import PiperVoice

    return PiperVoice.load(path)


def run(req):
    if req["Target"]:
        return translate(req["Text"], req["Target"])
    from piper import SynthesisConfig

    path = Path(req["Model"])
    if not path.exists() and req["Pack"]["Path"]:
        path = download(req["Pack"])
    engine = voice(path)
    config = SynthesisConfig(
        speaker_id=req["Speaker"],
        length_scale=165 / req["Rate"] if req["Rate"] else None,
    )
    with wave.open(req["Output"], "wb") as wav:
        engine.synthesize_wav(req["Text"], wav, config)
    return ""


with socket.socket(fileno=3) as server:
    server.settimeout(90)
    while True:
        try:
            client, _ = server.accept()
        except TimeoutError:
            Path(server.getsockname()).unlink(missing_ok=True)
            break
        with client:
            try:
                with client.makefile("rb") as f:
                    reply = {"Text": run(json.loads(f.readline()))}
            except Exception as e:  # noqa: BLE001 - Report model errors to this caller.
                reply = {"Error": str(e) or type(e).__name__}
            try:
                client.sendall(json.dumps(reply).encode())
            except ConnectionError:
                pass
