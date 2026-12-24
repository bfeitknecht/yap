import { parseArgs } from "node:util";

function words(line: string) {
  const args: string[] = [];
  let quote = "",
    word = "",
    escape = false,
    started = false;
  for (const c of line) {
    if (escape) {
      word += c;
      escape = false;
    } else if (c === "\\" && quote !== "'") escape = true;
    else if (quote) {
      if (c === quote) quote = "";
      else word += c;
    } else if (c === "'" || c === '"') quote = c;
    else if (/\s/.test(c)) {
      if (started) args.push(word);
      started = false;
      word = "";
      continue;
    } else word += c;
    started = true;
  }
  if (escape || quote) throw Error("Unfinished quote or escape.");
  if (started) args.push(word);
  return args;
}

export function command(line: string) {
  const [program, ...args] = words(line);
  if (program !== "yap") throw Error("Use yap --help to see commands.");
  const text = (args: string[]) => ({ args, format: "", download: "" });
  if (!args.length) return text(["--help"]);
  if (["voices", "doctor", "help", "completion"].includes(args[0])) {
    if (args.slice(1).some((s) => !/^([a-z]+|--all|-a|-h|--help)$/.test(s)))
      throw Error("Invalid command options.");
    return text(args);
  }
  for (let i = 0; i < args.length && args[i] !== "--"; i++) {
    if (["-p", "--pitch"].includes(args[i]) && /^-\d+$/.test(args[i + 1]))
      args.splice(i, 2, `--pitch=${args[i + 1]}`);
  }
  const { values, positionals } = parseArgs({
    args,
    allowPositionals: true,
    options: {
      voice: { type: "string", short: "v" },
      rate: { type: "string", short: "r" },
      pitch: { type: "string", short: "p" },
      language: { type: "string", short: "l" },
      pack: { type: "string" },
      "sample-rate": { type: "string" },
      "bit-depth": { type: "string" },
      output: { type: "string", short: "o" },
      format: { type: "string" },
      file: { type: "string", short: "f" },
      trim: { type: "boolean" },
      normalize: { type: "boolean" },
      "dry-run": { type: "boolean" },
      lines: { type: "boolean" },
      help: { type: "boolean", short: "h" },
      version: { type: "boolean" },
    },
  });
  if (values.help) return text(["--help"]);
  if (values.version) return text(["--version"]);
  if (values.voice === "?") return text(["voices"]);
  const { output, format, file, ...flags } = values;
  if (file && file !== "-")
    throw Error("Drop a text file on the terminal and use -f -.");
  if (output && !/^(?:-|[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,119})$/.test(output))
    throw Error("Use a filename without a path.");
  const safe = Object.entries(flags).map(([key, value]) =>
    value === true ? `--${key}` : `--${key}=${value}`,
  );
  if (file) safe.push("--file=-");
  if (values["dry-run"]) return text([...safe, "--", ...positionals]);
  if (values.lines) {
    if (output || values.pack) throw Error("--lines cannot export files.");
    safe.splice(safe.indexOf("--lines"), 1);
    if (!positionals.length && !file)
      return {
        args: [...safe, "--output=-", "--"],
        format: "stream",
        download: "",
      };
  }
  const download = output && output !== "-" ? output : "";
  const type = values.pack
    ? "zip"
    : (format ?? (download ? download.split(".").pop() : "wav"))!.toLowerCase();
  if (values.pack && format) throw Error("Packs use WAV files inside a ZIP.");
  safe.push("--output=-");
  if (!values.pack) safe.push(`--format=${type}`);
  return {
    args: [...safe, "--", ...positionals],
    format: type,
    download: download || (type === "wav" ? "" : `yap.${type}`),
  };
}
