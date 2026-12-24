import { command } from "./command";

const port = 7373;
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
      const { line, stdin } = await req.json();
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
