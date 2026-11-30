import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

const SITE = "https://ambierhq.com";
const BASE = "/skigard";
// Cloudflare Web Analytics is off until the owner sets the token (see docs/ops-log.md). No token, no beacon.
const cfToken = process.env.CF_WEB_ANALYTICS_TOKEN;

export default defineConfig({
  site: SITE,
  base: BASE,
  trailingSlash: "always",
  build: { format: "directory", inlineStylesheets: "always" },
  integrations: [
    starlight({
      title: "skigard",
      description: "A safer way to manage agent skills. skigard scans and scores each agent skill from 1 to 10, pins the exact bytes in a lockfile and installs in one command; strict mode asks a human first.",
      logo: { src: "./src/assets/mark.svg", alt: "skigard" },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/ambierhq/skigard" }],
      editLink: { baseUrl: "https://github.com/ambierhq/skigard/edit/main/website/" },
      customCss: ["./src/styles/fonts.css", "./src/styles/ambier-tokens.css", "./src/styles/skigard.css", "./src/styles/starlight.css"],
      components: {
        Head: "./src/components/Head.astro",
        Footer: "./src/components/Footer.astro",
      },
      head: [
        { tag: "meta", attrs: { property: "og:site_name", content: "skigard by Ambier" } },
        { tag: "meta", attrs: { property: "og:image", content: `${SITE}${BASE}/og.png` } },
        { tag: "meta", attrs: { property: "og:image:alt", content: "skigard: a safer way to manage agent skills" } },
        { tag: "meta", attrs: { name: "twitter:card", content: "summary_large_image" } },
        { tag: "meta", attrs: { name: "twitter:image", content: `${SITE}${BASE}/og.png` } },
        { tag: "meta", attrs: { name: "theme-color", content: "#16130E" } },
        ...(cfToken
          ? [{ tag: "script", attrs: { defer: true, src: "https://static.cloudflareinsights.com/beacon.min.js", "data-cf-beacon": JSON.stringify({ token: cfToken }) } }]
          : []),
      ],
      sidebar: [
        { label: "Start", items: ["docs/install", "docs/getting-started", "docs/concepts", "docs/faq", "docs/troubleshooting"] },
        { label: "Install per system", items: ["docs/install/macos", "docs/install/linux", "docs/install/windows", "docs/install/other"] },
        { label: "Guides", items: ["docs/customizing-skills", "docs/bundled-skill", "docs/project-installs", "docs/ci", "docs/writing-safe-skills", "docs/commands"] },
        { label: "Articles", items: ["guides/customize-an-agent-skill", "guides/review-agent-skills-before-installing", "guides/agent-skill-supply-chain-risks"] },
        { label: "Reference", items: ["docs/threat-model", "docs/review", "docs/lockfile", "docs/windows", "docs/harnesses", "docs/rules"] },
      ],
      lastUpdated: false,
      pagination: true,
      disable404Route: true,
    }),
  ],
});
