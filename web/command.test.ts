import { expect, test } from "bun:test";
import { command } from "./command";

test("speaker output needs no file or language", () => {
  expect(command("droid", "", "", "roger roger")).toBe(
    'yap -v droid "roger roger"',
  );
});

test("translation keeps the source text in the export command", () => {
  expect(command("whisper", "ja", "wav", "good morning")).toBe(
    'yap -v whisper --language ja -o whisper.wav "good morning"',
  );
});
