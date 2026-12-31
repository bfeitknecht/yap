# Voices

The Nix shell includes English, German, French and Spanish Piper models.
Use `yap -v '?'` to list presets, installed voices and available packs.
Speech and translation run offline. For an extra language, run `just voice ja`
while online. Then use `-v piper:ja` to speak Japanese text without translation.
Only the setup command downloads the extra model and configuration from
[Piper](https://huggingface.co/rhasspy/piper-voices/tree/6f75de497640247e030d7607ac2a5fe335b6f8e9).
The installer checks both SHA-256 hashes and saves the files in the user cache under `yap`.
Check the model card beside each voice for its terms.
The demo downloads a missing voice on first use and then runs the command.

For Swiss German, write dialect text. `-l ch` has no usable translator yet.

```nu
just voice ch
./bin/yap -v piper:ch "Grüezi mitenand, wie gaats?"
```

`ch` is Zürich. Other dialects are `ch-ag`, `ch-be`, `ch-bs`, `ch-gr`, `ch-lu`, `ch-sg` and `ch-vs`.
These [SwissDial voices](https://huggingface.co/d41k4n/piper-swissdial) use the ETH Zürich
[SwissDial](https://mtc.ethz.ch/research/natural-language-processing/swiss-voice.html) corpus.
The license is [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/): no commercial use.

The CLI and demo share a local worker over a private Unix socket.
It keeps the translator, Kokoro and the last two Piper models in memory after use.
It exits after 90 seconds without a request.

| Preset               | VCTK speaker | Target rate |
| -------------------- | ------------ | ----------- |
| `narrator` (default) | p226         | 178 wpm     |
| `story`              | p225         | 160 wpm     |
| `news`               | p232         | 170 wpm     |
| `guide`              | p228         | 155 wpm     |

Select any of the 109 speakers with its full name, such as `-v piper:p226`.
Piper treats `-r` as an approximate rate. It needs the model path in
`YAP_VCTK_MODEL` and the matching `.onnx.json` file beside it.

Without the model, macOS uses `say` and Linux uses eSpeak NG. `narrator` and
`story` use Daniel and Serena when installed, or British eSpeak NG otherwise.
You can also select an installed Apple voice directly, such as `-v Whisper`.
Apple supplies these voices through macOS. The project does not distribute them.

[Piper VCTK medium](https://huggingface.co/rhasspy/piper-voices/blob/6f75de497640247e030d7607ac2a5fe335b6f8e9/en/en_GB/vctk/medium/MODEL_CARD)
uses [VCTK 0.92](https://datashare.ed.ac.uk/handle/10283/3443) by Junichi Yamagishi,
Christophe Veaux and Kirsten MacDonald ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)).
The French voice uses [SIWIS](https://datashare.ed.ac.uk/handle/10283/2353) (CC BY 4.0).
The German and Spanish voices use the [Thorsten](https://github.com/thorstenMueller/Thorsten-Voice)
and [Davefx](https://github.com/OHF-Voice/voice-datasets) datasets (CC0).

`hal`, `missile`, `klatt`, `hush`, `intercom`, `probe` and `mainframe`
are eSpeak NG presets. Each sets a pitch, rate and voice variant.
Select a variant with its full `espeak:` name.

`-p` shifts pitch in semitones from −12 to 12. Pitch shifts require FFmpeg.
Pitch-shifted playback uses ALSA on Linux and `afplay` on macOS.

## Station voice

```nu
./bin/yap -v sbb "Abfahrt um 14:32 auf Gleis 7."
./bin/yap -v sbb -e station "Abfahrt um 14:32 auf Gleis 7."
```

`sbb` speaks German like a Swiss station announcement. It is a [Piper](https://github.com/OHF-Voice/piper1-gpl)
voice (GPL-3.0). It starts from the voice `kerstin` (CC0 dataset) and is fine-tuned with permission on public
recordings of SBB announcements. [Sidon](https://github.com/sarulab-speech/Sidon) v0.1 (MIT) removed noise and
echo from the recordings. SBB does not run or endorse this project. Say that the audio is synthetic.

Times, numbers, train types and French station names become words before synthesis. `8:04 Uhr` becomes
"acht Uhr null vier". `YAP_SBB` holds the path of the ONNX file. The `.onnx.json` file is next to it.

`-e station` works with every voice and needs FFmpeg. It compresses the speech, then adds the small speaker and
the noise of one real platform announcement. The two files in `station/` are filters that copy its tone.
They hold no speech.

## Classic voices

```nu
./bin/yap -v brian "He just gave away his queen."
./bin/yap -v google "Your destination is on the left."
./bin/yap -v tiktok "I tried this three times."
./bin/yap -v fred --pack cues -o cues.zip "start" "again" "stop"
```

These English presets approximate the named voices with local models.
`yap -v '?'` shows the actual engine. On macOS, `yap` prefers installed
Whisper, Fred, Victoria, Daniel, Samantha and Siri voices.

| Reference                    | Presets                                                         |
| ---------------------------- | --------------------------------------------------------------- |
| Chess Simp                   | `brian` (also `chesssimp`)                                      |
| Google Translate and TikTok  | `google`, `jessie` (also `tiktok`), `influencer`                |
| MacinTalk and Nuance         | `fred`, `victoria`, `air`, `daniel`, `samantha`, `siri`         |
| DECtalk and Microsoft        | `paul` (also `moonbase`), `sam`, `anna`                         |
| Microsoft Agent and AT&T     | `bonzi`, `peedy`, `merlin`, `mike`, `crystal`                   |
| IVONA, ElevenLabs and CapCut | `eric`, `joey`, `amy`, `adam`, `rachel`, `trickster`, `serious` |
| OpenAI                       | `alloy`, `echo`, `fable`, `onyx`, `nova`, `shimmer`             |
| Other speech services        | `jenny`, `aria`, `wavenet`, `gemini`, `cartesia`, `deepgram`    |

For the MacinTalk voices associated with “Satisfaction”, use `fred` and `victoria`.
`air` selects Apple Whisper at 118 wpm. [Pitchfork](https://pitchfork.com/reviews/albums/80-10000-hz-legend/)
describes a whispery MacinTalk voice. The exact Air voice is unconfirmed.
Without Apple voice data, `air` uses an eSpeak whisper. Check `yap -v '?'` for the active engine.

On Linux, the Nix shell includes [outSPOKEN](https://github.com/tgeczy/outspoken-speech).
Use your own Mac disk image with MacinTalk 3 for Whisper and Fred, or MacinTalk Pro for Victoria.
Set the data path before starting `just serve`.

```nu
$env.YAP_MACINTALK = (pwd | path join ".cache" "mac")
osp_extract system.img --out ($env.YAP_MACINTALK | path join macintalk outspoken)
osp_host --list $env.YAP_MACINTALK
./bin/yap -v air "There is a radio on the moon."
```

Nix includes [Kokoro 82M v1.0](https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX)
(Apache 2.0, about 105 MB with English voices). The worker mixes voice styles
before synthesis. No provider account or API key is needed.
