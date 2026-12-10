// Generates the docs changelog page from the repository's CHANGELOG.md.
//
// Writes docs/changelog.md (English) and the Italian copy under
// i18n/it/docusaurus-plugin-content-docs/current/changelog.md (the changelog is
// not translated). Run it before `docusaurus docs:version` so that every
// versioned copy carries the changelog of its release, and before every build.
//
// Docusaurus parses .md files as MDX, which rejects two things CHANGELOG.md
// uses: HTML comments and <https://...> autolinks. Both are rewritten here.
const fs = require('fs');
const path = require('path');

const websiteDir = path.resolve(__dirname, '..');
const source = path.resolve(websiteDir, '..', '..', 'CHANGELOG.md');
const targets = [
  path.join(websiteDir, 'docs', 'changelog.md'),
  path.join(websiteDir, 'i18n', 'it', 'docusaurus-plugin-content-docs', 'current', 'changelog.md'),
];

const frontMatter = ['---', 'id: changelog', 'title: Changelog', 'sidebar_label: Changelog', '---', ''].join('\n');

let body = fs.readFileSync(source, 'utf8').replace(/\r\n/g, '\n');
// The page title comes from the front matter.
body = body.replace(/^# Changelog\n/, '');
// MDX: drop HTML comments (on their own line, or inline).
body = body.replace(/^[ \t]*<!--[\s\S]*?-->[ \t]*\n/gm, '').replace(/<!--[\s\S]*?-->/g, '');
// MDX: turn <https://...> autolinks into [url](url).
body = body.replace(/<(https?:\/\/[^>\s]+)>/g, '[$1]($1)');

const content = frontMatter + body;
for (const target of targets) {
  const current = fs.existsSync(target) ? fs.readFileSync(target, 'utf8') : null;
  if (current === content) {
    console.log(`Up to date: ${path.relative(websiteDir, target)}`);
    continue;
  }
  fs.writeFileSync(target, content);
  console.log(`Updated: ${path.relative(websiteDir, target)}`);
}
