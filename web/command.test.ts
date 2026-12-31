import { expect, test } from "bun:test";
import { command } from "./command";

test("only the voice flag lists voices", () => {
  expect(command("yap -v '?'").args).toEqual(["-v", "?"]);
  expect(command("yap voices").format).toBe("wav");
});

test("live speech reads each prompt from stdin and returns audio", () => {
  expect(command("yap --lines -v hal")).toEqual({
    args: ["--voice=hal", "--output=-", "--"],
    format: "stream",
    download: "",
  });
  expect(() => command("yap --lines -o out.wav")).toThrow();
});

test("send quoted speech to the binary and return WAV to the browser", () => {
  expect(command(`yap -v narrator "plot twist"`).args).toEqual([
    "--voice=narrator",
    "--output=-",
    "--format=wav",
    "--",
    "plot twist",
  ]);
});

test("download packs without writing user paths", () => {
  const request = command("yap --pack calls -o samples.zip one 'two words'");
  expect(request.download).toBe("samples.zip");
  expect(request.args).toEqual([
    "--pack=calls",
    "--output=-",
    "--",
    "one",
    "two words",
  ]);
});

test("effects have a short flag", () => {
  expect(command("yap -e station -v sbb hallo").args).toContain(
    "--effect=station",
  );
});

test("negative semitones work as a separate argument", () => {
  expect(command("yap -p -3 hello").args).toContain("--pitch=-3");
});

test("keep file access and other programs out of the terminal", () => {
  for (const line of [
    "cat file",
    "yap -f/local",
    "yap --file=/local",
    "yap -o ../sample.wav text",
    "yap voices -f file",
    `yap "unfinished`,
  ]) {
    expect(() => command(line)).toThrow();
  }
  expect(command("yap -- -f file").args.slice(-3)).toEqual([
    "--",
    "-f",
    "file",
  ]);
});
