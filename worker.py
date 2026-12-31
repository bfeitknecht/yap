import json
import os
import re
import socket
import textwrap
import wave
from functools import cache, lru_cache
from pathlib import Path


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


@cache
def kokoro():
    import onnxruntime as ort
    from piper.phonemize_espeak import EspeakPhonemizer

    root = Path(os.environ["YAP_KOKORO"])
    vocab = json.loads((root / "tokenizer.json").read_text())["model"]["vocab"]
    opts = ort.SessionOptions()
    opts.intra_op_num_threads = 2
    model = ort.InferenceSession(str(root / "model_quantized.onnx"), opts)
    return model, vocab, EspeakPhonemizer()


@cache
def style(name):
    import numpy as np

    return np.fromfile(
        Path(os.environ["YAP_KOKORO"]) / (name + ".bin"), dtype="<f4"
    ).reshape(-1, 256)


def classic(req):
    import numpy as np

    model, vocab, phonemizer = kokoro()
    names = req["Style"].split()
    accent = "en-gb-x-rp" if names[0].startswith("b") else "en-us"
    speed = np.array([req["Rate"] / 165], dtype=np.float32)
    with wave.open(req["Output"], "wb") as wav:
        wav.setparams((1, 2, 24000, 0, "NONE", ""))
        for sentence in phonemizer.phonemize(accent, req["Text"]):
            # Kokoro uses single tokens for diphthongs and affricates.
            phones = "".join(sentence)
            for old, new in [
                ("aɪ", "I"),
                ("aʊ", "W"),
                ("eɪ", "A"),
                ("ɔɪ", "Y"),
                ("oʊ", "O"),
                ("əʊ", "Q"),
                ("dʒ", "ʤ"),
                ("tʃ", "ʧ"),
                ("ɚ", "əɹ"),
                ("ɐ", "ə"),
                ("ɾ", "T"),
            ]:
                phones = phones.replace(old, new)
            if accent == "en-us":
                phones = (
                    phones.replace("ɜːɹ", "ɜɹ").replace("ɜː", "ɜɹ").replace("ː", "")
                )
            for part in textwrap.wrap(phones, width=320):
                ids = [vocab[c] for c in part if c in vocab]
                if not ids:
                    continue
                mix = np.mean(
                    [style(name)[len(ids)] for name in names], axis=0, keepdims=True
                )
                audio = model.run(
                    None,
                    {
                        "input_ids": np.array([[0, *ids, 0]], dtype=np.int64),
                        "style": mix,
                        "speed": speed,
                    },
                )[0]
                wav.writeframes((np.clip(audio, -1, 1) * 32767).astype("<i2").tobytes())
        if not wav.getnframes():
            raise ValueError("No English speech in input")
    return ""


TRAINS = {
    "IC": "Intercity",
    "IR": "Interregio",
    "RE": "Regio Express",
    "EC": "Eurocity",
}
# How the voice says short forms and French names, in German spelling for eSpeak NG.
SAY = {
    "HB": "Hauptbahnhof",
    "EC": "Eurocity",
    "Biel/Bienne": "Biel",
    r"St\.": "Sankt",
    r"ca\.": "circa",
    "circa": "zirka",
    "Eurocity|EuroCity": "Eurossitti",
    "TGV": "Te Sche Weh",
    "Chur": "Kur",
    "Neuchâtel": "Nöschatell",
    "Lausanne": "Losann",
    "Yverdon-les-Bains": "Iwerdoh lä Bäh",
    "La Chaux-de-Fonds": "La Schohdefoh",
    "Delémont": "Delemoh",
    "Fribourg": "Friebur",
    "Morges": "Morsch",
    "Montreux": "Mongtrö",
    "Chiasso": "Kiasso",
}


def words(text):
    """Write a station announcement as the voice says it."""
    from num2words import num2words

    def number(n):
        return num2words(int(n), lang="de")

    def clock(m):
        hour = "ein" if int(m[1]) == 1 else number(m[1])
        minute = f"null {number(m[2])}" if int(m[2]) < 10 else number(m[2])
        return f"{hour} Uhr {minute}"

    text = re.sub(r"\b(IC|IR|RE|EC) ?(?=\d)", lambda m: TRAINS[m[1]] + " ", text)
    for old, new in SAY.items():
        text = re.sub(rf"\b(?:{old})(?!\w)", new, text)
    text = re.sub(r"\b1\. Klasse", "erste Klasse", text)
    text = re.sub(r"\b2\. Klasse", "zweite Klasse", text)
    text = re.sub(r"\b(\d{1,2})[:.](\d{2})\b( Uhr)?", clock, text)
    text = re.sub(r"\b0*1 Uhr\b", "ein Uhr", text)
    text = re.sub(r"\d+", lambda m: f" {number(m[0])} ", text)
    return " ".join(text.split()).replace(" ,", ",").replace(" .", ".")


@lru_cache(maxsize=2)
def voice(path):
    from piper import PiperVoice

    return PiperVoice.load(path)


def run(req):
    if req["Target"]:
        return translate(req["Text"], req["Target"])
    if req["Style"]:
        return classic(req)
    from piper import SynthesisConfig

    path = Path(req["Model"])
    if not path.exists() and req["Pack"]:
        path = Path(req["Pack"]) / path.name
        if not path.exists() or not Path(str(path) + ".json").exists():
            raise ValueError(
                f"Voice not installed: {path.stem}. Run just voice {req['Code']} before going offline"
            )
    engine = voice(path)
    text = req["Text"]
    config = SynthesisConfig(
        speaker_id=req["Speaker"],
        length_scale=165 / req["Rate"] if req["Rate"] else None,
    )
    if req["Station"]:
        text = words(text)
        config.noise_scale, config.noise_w_scale = 0.5, 0.333
    with wave.open(req["Output"], "wb") as wav:
        engine.synthesize_wav(text, wav, config)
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
