import { command } from "./command";

const lines: Record<string, string>[] = [
  {
    en: "roger roger",
    de: "verstanden, verstanden",
    fr: "bien reçu, bien reçu",
    ja: "了解、了解",
  },
  {
    en: "they are listening",
    de: "sie hören zu",
    fr: "ils écoutent",
    ja: "聞かれている",
  },
  {
    en: "the missile knows where it is",
    de: "die Rakete kennt ihre Position",
    fr: "le missile connaît sa position",
    ja: "ミサイルは自分の位置を知っている",
  },
  {
    en: "open the doors",
    de: "öffne die Türen",
    fr: "ouvre les portes",
    ja: "ドアを開けて",
  },
  {
    en: "the universe is expanding",
    de: "das Universum dehnt sich aus",
    fr: "l’univers est en expansion",
    ja: "宇宙は膨張している",
  },
];
const form = document.querySelector("form")!;
const voice = form.querySelector<HTMLSelectElement>("[name=voice]")!;
const preview = document.querySelector("code")!;
const answer = document.querySelector("#answer")!;
const face = document.querySelector("#face")!;
const copy = document.querySelector<HTMLButtonElement>("#copy")!;
let index = 0;
let timer: number;

function render() {
  const data = new FormData(form);
  const language = String(data.get("language"));
  const line = lines[index];
  preview.textContent = command(
    voice.value,
    language,
    String(data.get("format")),
    line.en,
  );
  answer.textContent = `↳ ${line[language || "en"]}`;
  copy.textContent = "copy";
  window.clearTimeout(timer);
  face.textContent = "[ • o • ]";
  timer = window.setTimeout(() => {
    face.textContent = [
      "[ • ‿ • ]",
      "[ - . - ]",
      "[ + _ + ]",
      "[   ◉   ]",
      "[ ∞ ‿ ∞ ]",
    ][voice.selectedIndex];
  }, 220);
}

voice.onchange = () => {
  index = voice.selectedIndex;
};
form.onchange = render;
form.onsubmit = (event) => {
  event.preventDefault();
  index = (index + 1) % lines.length;
  render();
};
copy.onclick = async () => {
  try {
    await navigator.clipboard.writeText(preview.textContent!);
    copy.textContent = "copied";
  } catch {
    window.getSelection()?.selectAllChildren(preview);
    copy.textContent = "select";
  }
};
render();
