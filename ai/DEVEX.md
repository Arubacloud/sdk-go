# Development Experience

## Build & test commands

```bash
make build        # go build ./...
make test         # run all tests with race detection and coverage
make test-short   # quick tests without coverage
make lint         # go fmt + go vet
make verify       # lint + test (recommended before committing)
make all          # tidy + lint + build + test
```

Run a single test:
```bash
go test -v -run TestName ./pkg/...
go test -v -run TestName ./internal/...
```

## Linting

The CI pipeline uses golangci-lint v2.11.4 (timeout 5 min). Active linters: `errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`, `misspell`, `unparam`, `unconvert`, `goconst`, `gocyclo`. Examples in `examples/all-resources` are excluded. The only generated code in the repo is mockgen output (`zz_mock_*_test.go` files); there is no `pkg/generated` directory.

## Reference documentation

- `docs/website/docs/intro.md` — Quick start: install, first client, first resource
- `docs/website/docs/walkthrough.md` — Full CRUD walkthrough with real resources
- `docs/website/docs/resources.md` — Full API groups and resource listing
- `docs/website/docs/filters.md` — Filter syntax and examples
- `docs/website/docs/response-handling.md` — Error handling patterns
- `docs/website/docs/async.md` — Async polling, wait helpers, and advanced WaitFor usage
- `docs/website/docs/multitenancy.md` — Multi-tenant client management
- `docs/website/docs/options.md` — Client configuration reference
- `pkg/aruba/aliases.go` — Typed enum constants for all resources

## Docs site

The Docusaurus site lives in `docs/website/`. Key doc targets:

```bash
make docs-serve       # local dev server (English locale)
make docs-serve-it    # local dev server with Italian locale
make docs-build       # production build (both locales)
make docs-test        # build + validate (runs in CI)
```

See `docs/README.md` for the full versioning and Italian-translation workflow.

When a change touches an English page under `docs/website/docs/`, update its Italian translation under `docs/website/i18n/it/docusaurus-plugin-content-docs/current/` in the same PR: the Italian site silently falls back to English for untranslated pages, and the `docs-i18n.yml` check fails the PR otherwise. Do not edit `docs/website/docs/changelog.md` by hand: it is generated from `CHANGELOG.md` (`npm run sync-changelog`).

## Releasing

GitHub **immutable releases** are enabled on this repository: once a release is published, its tag can never be moved or deleted (not even after deleting the release), and its assets are locked. Mistakes cannot be undone, so follow these steps in order:

1. **Release PR** (`chore(release): bump to vX.Y.Z and update changelog`):
   - bump `Version` in `pkg/aruba/version.go`;
   - in `CHANGELOG.md`, move the `Unreleased` entries to `## [X.Y.Z] — YYYY-MM-DD` (each entry with its PR number), leave an empty `## [Unreleased]`, and update the compare links at the bottom (`[Unreleased]` and the new `[X.Y.Z]`);
   - check that the English docs changes of the release have their Italian translation.
2. Merge the release PR.
3. **Create the GitHub release as a draft**, from `main`:
   - tag **`vX.Y.Z`** (with the `v`: Go modules ignore tags without it), title `vX.Y.Z`;
   - generate the notes with the **previous `v` tag** as the base, so they list every PR of the release;
   - add an "Upgrade notes" section for behaviour changes users may notice.
4. Review the draft (tag, target, notes), then **publish** it.
5. The `docs-version.yml` workflow opens the PR `docs: add version X.Y.Z` (versioned docs, generated changelog, Italian translation). CI skips the docs build on `docs/version-*` branches: check the content and merge it; `docs.yml` then deploys the site.
6. Check: `go list -m github.com/Arubacloud/sdk-go@vX.Y.Z`, and the docs site shows the new version in English and Italian.
