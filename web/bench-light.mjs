import * as runtime from "react/jsx-runtime";
import { readFileSync, writeFileSync } from "node:fs";
import { createHighlighterCore } from "shiki/core";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";
import { bundledLanguages, bundledLanguagesAlias } from "shiki/langs";
import { bundledThemes } from "shiki/themes";
const THEME = "github-dark-default";
async function lightHighlighter() {
  const h = await createHighlighterCore({ engine: createJavaScriptRegexEngine(), themes: [bundledThemes[THEME]()], langs: [] });
  const load = h.loadLanguage.bind(h);
  h.loadLanguage = (...langs) => load(...langs.map((l) => {
    if (typeof l !== "string") return l;
    const name = bundledLanguages[l] ? l : bundledLanguagesAlias[l]?.name ?? l;
    return bundledLanguages[name]?.() ?? l;
  }));
  return h;
}
const { evaluate } = await import("@mdx-js/mdx");
const rehypeSlug = (await import("rehype-slug")).default;
const rehypePrettyCode = (await import("rehype-pretty-code")).default;
const remarkGfm = (await import("remark-gfm")).default;
const page = JSON.parse(readFileSync(process.argv[2], "utf8"));
const mode = process.argv[3];
const opts = mode === "light" ? { getHighlighter: lightHighlighter, theme: THEME, keepBackground: false } : { theme: THEME, keepBackground: false };
const run = async () => (await evaluate(page.content, { ...runtime, remarkPlugins: [remarkGfm], rehypePlugins: [rehypeSlug, [rehypePrettyCode, opts]] })).default;
const s = performance.now(); const C = await run(); console.log(mode, "cold ms", (performance.now() - s).toFixed(0));
const s2 = performance.now(); await run(); console.log(mode, "warm ms", (performance.now() - s2).toFixed(0));
