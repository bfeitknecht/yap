import packs from "../voice-packs.json";
import { command } from "./command";

const installs = new Map<string, Promise<void>>();

function install(code: string) {
  let job = installs.get(code);
  if (!job) {
    job = (async () => {
      const child = Bun.spawn(
        [process.env.YAP_PYTHON!, "-I", "install_voice.py", code],
        { cwd: "..", stdout: "ignore", stderr: "inherit" },
      );
      if ((await child.exited) !== 0)
        throw Error(`Could not download the ${code} voice. Try again.`);
    })().finally(() => installs.delete(code));
    // A canceled browser request leaves no one waiting for the error.
    job.catch(() => {});
    installs.set(code, job);
  }
  return job;
}

const port = 8080;
const hosts = new Set([`localhost:${port}`, `127.0.0.1:${port}`]);
const server = Bun.serve({
  hostname: "127.0.0.1",
  port,
  maxRequestBodySize: 16384,
  idleTimeout: 60,
  async fetch(req) {
    const url = new URL(req.url);
    if (!hosts.has(url.host))
      return new Response("Invalid host", { status: 403 });
    if (req.method === "GET") {
      const path = url.pathname === "/" ? "/index.html" : url.pathname;
      if (!/^\/index(?:-[\w-]+)?\.(html|js|css)$/.test(path))
        return new Response(null, { status: 404 });
      return new Response(Bun.file(`dist${path}`), {
        headers: {
          "X-Frame-Options": "SAMEORIGIN",
          "Cache-Control": "no-store",
        },
      });
    }
    if (
      req.method !== "POST" ||
      url.pathname !== "/run" ||
      req.headers.get("origin") !== url.origin ||
      req.headers.get("content-type") !== "application/json"
    )
      return new Response("Forbidden", { status: 403 });
    try {
      const { line, stdin, voice } = await req.json();
      if (
        typeof line !== "string" ||
        typeof stdin !== "string" ||
        line.length > 2048 ||
        stdin.length > 4096 ||
        /[\x00-\x1f]/.test(line)
      )
        throw Error("Invalid command or input too long.");
      const { args, format, download } = command(line);
      if (format === "stream" && !stdin)
        return new Response(null, { status: 204 });
      if (typeof voice === "string" && Object.hasOwn(packs, voice)) {
        server.timeout(req, 0);
        await install(voice);
        server.timeout(req, 60);
      }
      const child = Bun.spawn(["../bin/yap", ...args], {
        stdin: new Blob([stdin]),
        stdout: "pipe",
        stderr: "pipe",
        env: { ...process.env, NO_COLOR: "1" },
        timeout: 45000,
        signal: req.signal,
      });
      const [data, error, code] = await Promise.all([
        new Response(child.stdout).arrayBuffer(),
        new Response(child.stderr).text(),
        child.exited,
      ]);
      const missing = error.match(/just voice\s+([a-z-]+)/)?.[1];
      if (code !== 0 && !voice && missing && Object.hasOwn(packs, missing)) {
        void install(missing).catch(() => {});
        return new Response(missing, { status: 202 });
      }
      if (code !== 0)
        return new Response(error || "yap stopped.", { status: 400 });
      return new Response(data, {
        headers: {
          "Content-Type":
            format === "wav" || format === "stream"
              ? "audio/wav"
              : format
                ? "application/octet-stream"
                : "text/plain; charset=utf-8",
          "X-Download": download,
          "Cache-Control": "no-store",
        },
      });
    } catch (e) {
      return new Response(e instanceof Error ? e.message : "Invalid request.", {
        status: 400,
      });
    }
  },
});
console.log(`yap   ${server.url}`);
