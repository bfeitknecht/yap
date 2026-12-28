const canvas = document.querySelector<HTMLCanvasElement>("#wave")!;
const play = document.querySelector<HTMLButtonElement>("#play")!;
const save = document.querySelector<HTMLAnchorElement>("#save")!;
const status = document.querySelector("output")!;
const audio = new Audio();
let context: AudioContext | undefined;
let samples: Float32Array | undefined;
let url = "";

function draw() {
  const g = canvas.getContext("2d")!;
  const width = (canvas.width = canvas.clientWidth * devicePixelRatio);
  const height = (canvas.height = canvas.clientHeight * devicePixelRatio);
  const step = 4 * devicePixelRatio;
  for (let x = 0; x < width; x += step) {
    let peak = 0;
    if (samples) {
      const end = Math.min(
        samples.length,
        ((x + step) * samples.length) / width,
      );
      for (let i = Math.floor((x * samples.length) / width); i < end; i += 8)
        peak = Math.max(peak, Math.abs(samples[i]));
    }
    const h = Math.max(2 * devicePixelRatio, peak * height);
    g.fillStyle =
      x / width < audio.currentTime / audio.duration ? "#eee" : "#555";
    g.fillRect(x, (height - h) / 2, 2 * devicePixelRatio, h);
  }
}
new ResizeObserver(draw).observe(canvas);
audio.ontimeupdate = draw;
audio.onplay = () => {
  play.classList.add("playing");
  play.textContent = "pause";
};
audio.onpause = () => {
  play.classList.remove("playing");
  play.textContent = "play";
};
play.onclick = () => (audio.paused ? void audio.play() : audio.pause());
export function stop() {
  audio.pause();
  audio.currentTime = 0;
}
export function unlock() {
  context ??= new AudioContext();
  void context.resume();
}
export async function receive(res: Response) {
  const name = res.headers.get("X-Download");
  const blob = await res.blob();
  if (url) URL.revokeObjectURL(url);
  url = URL.createObjectURL(blob);
  save.href = url;
  save.download = name || "yap.wav";
  save.hidden = false;
  play.disabled = true;
  samples = undefined;
  draw();
  if (name) save.click();
  if (blob.type === "audio/wav") {
    const decoded = await context!.decodeAudioData(await blob.arrayBuffer());
    samples = decoded.getChannelData(0);
    audio.src = url;
    play.disabled = false;
    status.value = `${decoded.duration.toFixed(2)}s`;
    draw();
    if (!name)
      await audio.play().catch(() => {
        status.value = "press play";
      });
  } else status.value = `${Math.ceil(blob.size / 1024)} KiB`;
  return name;
}
