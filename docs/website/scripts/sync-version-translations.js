const fs = require('fs');
const path = require('path');

// Get the docs/website directory (parent of scripts)
// __dirname will be scripts/ when running from package.json
const docsWebsiteDir = path.resolve(__dirname, '..');
const versionsFile = path.resolve(docsWebsiteDir, 'versions.json');
const translationsSource = path.resolve(docsWebsiteDir, 'i18n', 'it', 'docusaurus-plugin-content-docs', 'current');
const i18nBase = path.resolve(docsWebsiteDir, 'i18n', 'it', 'docusaurus-plugin-content-docs');
const versionedDocsBase = path.resolve(docsWebsiteDir, 'versioned_docs');

// Read versions (support both array and file existence)
let versions = [];
if (fs.existsSync(versionsFile)) {
  versions = JSON.parse(fs.readFileSync(versionsFile, 'utf8'));
}
if (!Array.isArray(versions) || versions.length === 0) {
  console.log('No versions found in versions.json, nothing to sync.');
  process.exit(0);
}

// Get all files from current translations (only .md and current.json)
const sourceFiles = fs.readdirSync(translationsSource, { withFileTypes: true })
  .filter(dirent => dirent.isFile() && (dirent.name.endsWith('.md') || dirent.name === 'current.json'))
  .map(dirent => dirent.name);

console.log(`Syncing translations from 'current' to ${versions.length} versions...`);

// Copy translations to each version
versions.forEach(version => {
  const versionDir = path.join(i18nBase, `version-${version}`);

  // A released version's translation is frozen: only files that are missing are created,
  // so that later changes to 'current' never rewrite the docs of older versions.
  // (`docusaurus docs:version` itself copies the Italian pages of 'current' into the new
  // version's folder, so the folder may already exist with its pages but no version JSON.)
  if (!fs.existsSync(versionDir)) {
    fs.mkdirSync(versionDir, { recursive: true });
    console.log(`Created directory: ${versionDir}`);
  }
  // docs:version also copies current.json, which belongs to 'current' only.
  const strayCurrentJSON = path.join(versionDir, 'current.json');
  if (fs.existsSync(strayCurrentJSON)) {
    fs.unlinkSync(strayCurrentJSON);
    console.log(`  Removed version-${version}/current.json`);
  }

  // Copy each missing file
  sourceFiles.forEach(file => {
    const sourceFile = path.join(translationsSource, file);
    const destFileName = file === 'current.json' ? `version-${version}.json` : file;
    const finalDestFile = path.join(versionDir, destFileName);
    if (fs.existsSync(finalDestFile)) {
      return;
    }
    // Translate only the pages that the English docs of this version have.
    if (file !== 'current.json' && !fs.existsSync(path.join(versionedDocsBase, `version-${version}`, file))) {
      return;
    }

    // For current.json, rename to version-{version}.json and update content
    if (file === 'current.json') {

      // Read and update the JSON content
      const content = JSON.parse(fs.readFileSync(sourceFile, 'utf8'));
      // Label and badge show the version number instead of "Next"
      content['version.label'] = { message: version, description: `The label for version ${version}` };
      content['version.badge'] = { message: version, description: `The badge for version ${version}` };
      for (const value of Object.values(content)) {
        if (value && typeof value.description === 'string') {
          value.description = value.description.replace('version current', `version ${version}`);
        }
      }

      fs.writeFileSync(finalDestFile, JSON.stringify(content, null, 2) + '\n');
      console.log(`  Copied and updated ${file} -> version-${version}/${destFileName}`);
    } else {
      // For markdown files, copy as-is
      fs.copyFileSync(sourceFile, finalDestFile);
      console.log(`  Copied ${file} -> version-${version}/${file}`);
    }
  });
});

console.log('Translation sync completed!');
