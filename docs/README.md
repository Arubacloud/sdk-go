# Documentation

This directory contains the documentation for the Aruba Cloud SDK for Go.

## Development

### Prerequisites

- Node.js 18+ and npm

### Local Development (Without Versions)

When you first set up the documentation, versioning is disabled by default. This allows you to develop and test locally without needing to create versions first.

**Using Make (recommended):**

1. Install dependencies:
   ```bash
   make docs-install
   ```

2. Start the development server:
   ```bash
   make docs-serve
   # or simply
   make docs
   ```

3. Open [http://localhost:3000](http://localhost:3000) in your browser.

**Using npm directly:**

1. Install dependencies:
   ```bash
   cd docs/website
   npm install
   ```

2. Start the development server:
   ```bash
   npm start
   ```

3. Open [http://localhost:3000](http://localhost:3000) in your browser.

### Testing the Build Locally

To test the production build locally (simulates what CI does):

```bash
# Using Make (builds and serves in one command)
make docs-serve-build

# Or step by step
make docs-build    # Build the documentation
make docs-test     # Test and validate
cd docs/website && npm run serve  # Serve the built site
```

The built files will be in the `docs/build/` directory. The `docs-serve-build` target builds and serves the production version, which is useful for testing exactly what will be deployed.

### Building

To build the documentation for production:

```bash
make docs-build
# or
cd docs/website && npm run build
```

The built files will be in the `docs/build/` directory.

## Versioning

The documentation supports versioning, allowing multiple versions to be maintained simultaneously.

### Testing with Versions Enabled

Once you've created your first version and enabled versioning:

1. **Enable versioning in the configuration file**:
   - Remove `disableVersioning: true,` from the docs configuration
   - Uncomment the `docsVersionDropdown` in the navbar items

2. **Test locally**:
   ```bash
   make docs-serve
   ```
   The version dropdown will appear in the navbar, and you can switch between versions.

### Creating a New Version

When you release a new version of the SDK:

1. **First version only**: Enable versioning in the configuration file:
   - Remove `disableVersioning: true,` from the docs configuration
   - Uncomment the `docsVersionDropdown` in the navbar items

2. Publish a GitHub release whose tag is the version with a `v` prefix (e.g., `v1.0.0`).
   See "Releasing" in `ai/DEVEX.md` for the full release procedure.

3. The `docs-version.yml` workflow will automatically:
   - Extract the version from the release tag
   - Regenerate the changelog page from `CHANGELOG.md`
   - Create a versioned copy of the current documentation and its Italian translation
   - Open a pull request `docs: add version <version>` from the branch `docs/version-<version>`

4. Review and merge that pull request. If the branch `docs/version-<version>` already exists
   (for example because the release was edited), the workflow leaves it untouched; delete the
   branch and re-run the workflow to regenerate it.

Alternatively, you can create a version manually:

```bash
npm run version <version>
```

For example:
```bash
npm run version 1.0.0
```

This will:
- Regenerate the changelog page from `CHANGELOG.md`
- Copy the current `docs/` content to `versioned_docs/version-1.0.0/`
- Create a versioned sidebar at `versioned_sidebars/version-1.0.0-sidebars.json`
- Update `versions.json` with the new version
- Create the Italian translation of the new version (see below)

### Version Structure

- **Current/Next**: The latest documentation (from `docs/` folder) is labeled as "Next" and is accessible at the root path
- **Versioned**: Older versions are stored in `versioned_docs/` and accessible at `/version-<version>/`

### Version Dropdown

The navbar includes a version dropdown that allows users to switch between different documentation versions.

### Italian Translations

The site is available in English (default) and Italian. When an Italian page is missing,
Docusaurus silently shows the English one, so translations must be kept up to date by hand:

- **Current docs**: every change to a page in `docs/` must update its Italian translation in
  `i18n/it/docusaurus-plugin-content-docs/current/` in the same pull request. The
  `docs-i18n.yml` workflow fails a pull request that does not; when a change needs no translation,
  a maintainer can add the `i18n-skip` label.
- **Versions**: each version needs its own folder
  `i18n/it/docusaurus-plugin-content-docs/version-<version>/` with the translated pages and a
  `version-<version>.json` (version label, badge and sidebar category labels). From the
  `docs/website` directory, run:

  ```bash
  npm run sync-version-translations
  ```

  This creates the folder of every version listed in `versions.json` that has none, by copying
  the current Italian docs. Existing folders are left untouched: the translation of a released
  version is frozen. `npm run version` and the release workflow run it automatically.

### Changelog Page

The docs changelog page is generated from the repository's `CHANGELOG.md`; do not edit
`docs/changelog.md` by hand. From the `docs/website` directory, run:

```bash
npm run sync-changelog
```

It writes `docs/changelog.md` and its Italian copy (the changelog is not translated), adapting the
content to MDX (HTML comments are dropped and `<https://...>` links become `[url](url)`). The build
jobs of `docs.yml` and `npm run version` run it automatically.

## Deployment

The documentation is automatically deployed to GitHub Pages when changes are pushed to the `main` branch. The deployment is handled by the `.github/workflows/docs.yml` workflow.

## CI/CD

The documentation has two GitHub Actions workflows:

1. **docs.yml**: Builds, tests, and deploys the documentation
   - Runs on pushes to `main` and pull requests that change the docs or `CHANGELOG.md`
   - Generates the changelog page, tests for broken links and validates markdown
   - Deploys to GitHub Pages on `main` branch

2. **docs-version.yml**: Creates versioned documentation
   - Triggers when a GitHub release is published or edited
   - Creates a versioned copy of the documentation and its Italian translation
   - Opens a pull request with the versioned docs

3. **docs-i18n.yml**: Checks the Italian translations
   - Runs on pull requests that change the docs
   - Fails when an English page changes without its Italian translation (`i18n-skip` label to bypass)
