import { copyFile, mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { apiURL } from "../ipv6/config.js";

const output = process.argv[2];
const siteKey = process.env.IPV6_TURNSTILE_SITE_KEY?.trim();
if (!output || !siteKey) {
  throw new Error("Provide an output directory and IPV6_TURNSTILE_SITE_KEY.");
}

await mkdir(output); // Require a fresh directory; never publish stale files.
for (const name of [
  "index.html",
  "styles.css",
  "app.js",
  "send.mjs",
  "favicon.ico",
  "github-mark.svg",
  "robots.txt",
  "sitemap.xml",
]) {
  await copyFile(
    new URL(`../ipv6/${name}`, import.meta.url),
    join(output, name),
  );
}
await writeFile(
  join(output, "config.js"),
  `export const siteKey = ${JSON.stringify(siteKey)};\nexport const apiURL = ${JSON.stringify(apiURL)};\n`,
);
