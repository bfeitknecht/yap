import { FitAddon, init, Terminal } from "ghostty-web";
import { receive, stop, unlock } from "./player";

const host = document.querySelector<HTMLElement>("#terminal")!;
const run = document.querySelector<HTMLButtonElement>("#run")!;
const status = document.querySelector("output")!;
const history: string[] = [];
let index = 0;
let line = "";
let cursor = 0;
let stdin = "";
let stream = "";
let suggest = true;
let active: AbortController | undefined;
const examples =
  document.querySelectorAll<HTMLButtonElement>("button[data-line]");
const sample = examples[0].dataset.line!;
const term = await open();

async function open() {
  await Promise.all([init(), document.fonts.ready]);
  const terminal = new Terminal({
    fontFamily: getComputedStyle(document.body).fontFamily,
    fontSize: window.innerWidth < 600 ? 14 : window.innerWidth < 1000 ? 17 : 20,
    cursorBlink: !matchMedia("(prefers-reduced-motion: reduce)").matches,
    cursorStyle: "bar",
    theme: {
      background: "#101010",
      foreground: "#ededed",
      cursor: "#ededed",
      selectionBackground: "#555555",
      brightBlack: "#999999",
    },
    convertEol: true,
  });
  const fit = new FitAddon();
  terminal.loadAddon(fit);
  // Ghostty focuses the host twice on open. Keep the phone keyboard closed.
  host.inert = matchMedia("(pointer: coarse)").matches;
  terminal.open(host);
  if (host.inert) setTimeout(() => (host.inert = false), 0);
  host.autocapitalize = "off";
  host.setAttribute("autocorrect", "off");
  host.enterKeyHint = "go";
  if (terminal.textarea) {
    terminal.textarea.autocapitalize = "off";
    terminal.textarea.setAttribute("autocorrect", "off");
    terminal.textarea.enterKeyHint = "go";
    terminal.textarea.setAttribute("aria-label", "Command");
  }
  const viewport = window.visualViewport;
  if (viewport) {
    const resize = () => {
      if (viewport.scale === 1)
        document.body.style.height = `${viewport.height}px`;
    };
    viewport.addEventListener("resize", resize);
    resize();
  }
  fit.fit();
  fit.observeResize();
  return terminal;
}

function print(text: string) {
  term.writeln(text.replace(/[\x00-\x08\x0b-\x1f\x7f-\x9f]/g, "").trimEnd());
}

function draw() {
  for (const button of examples) {
    button.ariaCurrent =
      button.dataset.line === (suggest ? sample : line) ? "true" : null;
  }
  const chars = Array.from(line);
  cursor = Math.max(0, Math.min(cursor, chars.length));
  const width = Math.max(4, term.cols - 4);
  const start = Math.max(0, cursor - width + 1);
  const value = suggest
    ? `\x1b[37m${sample.slice(0, width)}\x1b[0m`
    : chars.slice(start, start + width).join("");
  term.write(
    `\r\x1b[2K\x1b[90m${start ? "…" : stream ? ">" : "$"}\x1b[0m ${value}\r\x1b[${cursor - start + 2}C`,
  );
}

function edit(value: string) {
  if (active) return;
  suggest = false;
  line = value;
  cursor = Array.from(line).length;
  draw();
  if (!matchMedia("(pointer: coarse)").matches) term.focus();
}

async function execute() {
  if (active) return;
  const request = suggest ? sample : line.trim();
  suggest = false;
  term.write(`\r\x1b[2K${stream ? ">" : "$"} ${request}\n`);
  line = "";
  cursor = 0;
  if (!request && stream) {
    stream = "";
    run.textContent = "run ↵";
  }
  if (!request || (!stream && request === "clear")) {
    if (request) term.write("\x1b[2J\x1b[3J\x1b[H");
    draw();
    return;
  }
  if (history.at(-1) !== request) history.push(request);
  index = history.length;
  active = new AbortController();
  run.textContent = "stop";
  status.value = "running";
  stop();
  try {
    unlock();
    const res = await fetch("/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        line: stream || request,
        stdin: stream
          ? request
          : request.includes("-f") || request.includes("--file")
            ? stdin
            : "",
      }),
      signal: active.signal,
    });
    if (res.status === 204) {
      stream = request;
      print("# Enter text to speak. Send a blank line to exit.");
    } else if (
      !res.ok ||
      res.headers.get("Content-Type")?.startsWith("text/")
    ) {
      print(await res.text());
    } else {
      const name = await receive(res);
      if (name) print(`↓ ${name}`);
    }
  } catch (e) {
    print(
      active.signal.aborted
        ? "^C"
        : e instanceof Error
          ? e.message
          : "Start the CLI with just serve.",
    );
  } finally {
    active = undefined;
    run.textContent = stream ? "send ↵" : "run ↵";
    if (status.value === "running") status.value = "ready";
    term.writeln("");
    draw();
  }
}

function cancel() {
  stop();
  stream = "";
  run.textContent = "run ↵";
  if (active) {
    active.abort();
    return;
  }
  term.writeln("^C");
  edit("");
}

function handle(data: string) {
  if (data === "\x03" || data === "\x04") {
    cancel();
    return;
  }
  if (active) return;
  const chars = Array.from(line);
  switch (data) {
    case "\r":
    case "\n":
      void execute();
      return;
    case "\x1b[A":
    case "\x1b[B":
      index = Math.min(
        history.length,
        Math.max(0, index + (data.endsWith("A") ? -1 : 1)),
      );
      edit(history[index] ?? "");
      return;
    case "\x1b[C":
      if (suggest) {
        edit(sample);
        return;
      }
      cursor++;
      break;
    case "\x1b[D":
      cursor--;
      break;
    case "\x01":
    case "\x1b[H":
      cursor = 0;
      break;
    case "\x05":
    case "\x1b[F":
      cursor = chars.length;
      break;
    case "\x15":
    case "\x1b":
      edit("");
      return;
    case "\x0c":
      term.write("\x1b[2J\x1b[3J\x1b[H");
      break;
    case "\x08":
    case "\x7f":
      if (cursor) chars.splice(--cursor, 1);
      break;
    case "\x1b[3~":
      chars.splice(cursor, 1);
      break;
    default: {
      if (data.startsWith("\x1b")) return;
      const insert = Array.from(data.replace(/[\x00-\x1f\x7f-\x9f]/g, " "));
      if (chars.length + insert.length > 2048) return;
      chars.splice(cursor, 0, ...insert);
      cursor += insert.length;
    }
  }
  suggest = false;
  line = chars.join("");
  draw();
}
term.onData(handle);
const keys: Record<string, string> = {
  Enter: "\r",
  Backspace: "\x7f",
  ArrowUp: "\x1b[A",
  ArrowDown: "\x1b[B",
  ArrowLeft: "\x1b[D",
  ArrowRight: "\x1b[C",
  Home: "\x1b[H",
  End: "\x1b[F",
  Delete: "\x1b[3~",
  Escape: "\x1b",
};
host.addEventListener(
  "keydown",
  (e) => {
    if (e.key === "Tab") {
      e.stopImmediatePropagation();
      return;
    }
    if (e.isComposing || e.code || !Object.hasOwn(keys, e.key)) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    handle(keys[e.key]);
  },
  true,
);
term.onResize(() => {
  if (!active) draw();
});
for (const button of document.querySelectorAll<HTMLButtonElement>(
  "button[data-command],button[data-line]",
)) {
  button.onclick = () => {
    if (active) return;
    stream = "";
    run.textContent = "run ↵";
    edit(button.dataset.command ?? button.dataset.line!);
    if (button.dataset.command) void execute();
  };
}
run.onpointerdown = (event) => event.preventDefault();
run.onclick = () => {
  if (active) cancel();
  else void execute();
};
host.ondragover = (e) => e.preventDefault();
host.ondrop = async (e) => {
  e.preventDefault();
  const file = e.dataTransfer?.files[0];
  if (!file || active) return;
  if (file.size > 4096) {
    status.value = "4 KiB limit";
    return;
  }
  stdin = await file.text();
  stream = "";
  run.textContent = "run ↵";
  edit("yap -f -");
};

term.writeln(
  "\x1b[90m# Type or pick an example.\n# Press Enter or tap run.\x1b[0m\n",
);
draw();
