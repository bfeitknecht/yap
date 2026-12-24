export function command(
  voice: string,
  language: string,
  format: string,
  line: string,
) {
  const args = ["yap", "-v", voice];
  if (language) args.push("--language", language);
  if (format) args.push("-o", `${voice}.${format}`);
  return [...args, `"${line}"`].join(" ");
}
