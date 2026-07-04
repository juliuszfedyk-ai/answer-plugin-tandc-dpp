# answer-plugin-tandc-dpp

An [Apache Answer](https://answer.apache.org) plugin that requires users to
agree to the latest **Terms and Conditions** and **Data Privacy Policy** before
they can keep using their account.

Administrators manage each document independently: toggle whether agreement is
required, publish immutable, numbered versions from a Markdown editor, and copy
any version's Markdown. When a user is behind on a required document, a
full-screen gate blocks the app until they accept the current version.

---

## Features

- **Two documents** — Terms and Conditions (`tandc`) and Data Privacy Policy
  (`dpp`), each managed separately.
- **Per-document requirement toggle** — turn the "must agree" requirement on or
  off for each document.
- **Versioning** — each document has a list of versions with:
  - a sequential single-digit-style version number (1, 2, 3, …),
  - the publish date/time,
  - a **Copy markdown** button.
- **Markdown editor** — compose the next version with a live edit/preview
  toggle.
- **Irreversible publish** — publishing asks for confirmation and cannot be
  undone; the new version immediately becomes the *current* one.
- **Agreement enforcement** — the latest published version is the current one.
  Each user's agreed version number is stored. On login the plugin checks the
  agreed version against the current version and, if it is lower, presents a
  blocking gate to accept the current version.

## How it works

The plugin has a Go backend and a React frontend that ship together in one
repository, built into Answer with a single `--with` flag.

### Backend (Go)

A single struct implements three Answer plugin interfaces:

- `plugin.Base` — plugin identity.
- `plugin.Agent` — HTTP routes (see [API](#api)).
- `plugin.KVStorage` — persistence in the core `plugin_kv_storage` table,
  scoped to this plugin's slug. Document metadata, versions, and per-user
  agreements are stored as JSON rows. Caching is disabled so the irreversible
  publish flow always reads a fresh "latest version".

Data model (KV groups):

| Group            | Key                | Value (JSON)                                        |
| ---------------- | ------------------ | --------------------------------------------------- |
| `meta`           | `tandc` / `dpp`    | `{ "required": bool, "latest": int }`               |
| `version_<doc>`  | version number     | `{ "version": int, "markdown": str, "published_at": unix }` |
| `agreement`      | user id            | `{ "tandc": int, "dpp": int, "tandc_at": unix, "dpp_at": unix }` |

### Frontend (React)

- **Admin page** — registered as a `route`-type plugin at **`/legal-admin`**.
  Version list, copy-markdown, Markdown editor, and publish-with-confirmation.
  All admin endpoints are protected by Answer's `AdminAuth` middleware; a
  non-admin sees an access notice.
- **Gate** — Answer has no global plugin render slot, so the gate mounts its own
  React root into a `<div>` appended to `<body>`. It polls the authenticated
  *pending* endpoint and, whenever a required document is out of date for the
  logged-in user, shows a blocking overlay until every pending document is
  accepted.

### API

Mounted by the `Agent` interface.

| Method | Path | Auth | Purpose |
| ------ | ---- | ---- | ------- |
| GET  | `/answer/api/v1/plugin/tandc_dpp/documents` | none | Current published version of each document (for public viewing). |
| GET  | `/answer/api/v1/plugin/tandc_dpp/pending` | user | Required documents the current user has not yet agreed to. |
| POST | `/answer/api/v1/plugin/tandc_dpp/accept` | user | Record agreement to the current version of the given documents. Body: `{ "documents": ["tandc","dpp"] }` (empty = all). |
| GET  | `/answer/admin/api/plugin/tandc_dpp/admin/documents` | admin | Both documents with all versions. |
| POST | `/answer/admin/api/plugin/tandc_dpp/admin/documents/:doc/required` | admin | Toggle the requirement. Body: `{ "required": bool }`. |
| POST | `/answer/admin/api/plugin/tandc_dpp/admin/documents/:doc/versions` | admin | Publish a new version. Body: `{ "markdown": "..." }`. |

## Build & install

Plugins are compiled into a fresh Answer binary with the Answer CLI:

```bash
answer build --with github.com/juliuszfedyk-ai/answer-plugin-tandc-dpp -o ./answer-with-plugin
./answer-with-plugin run
```

Then, in Answer's admin console, open **Plugins**, enable **Terms & Data
Privacy**, and visit **`/legal-admin`** to publish the first version of each
document and turn on the requirement.

For local development against a checkout, point `--with` at the local path:

```bash
answer build --with github.com/juliuszfedyk-ai/answer-plugin-tandc-dpp@latest=/path/to/answer_tandc_dpp_plugin
```

## Enforcement scope (important)

An Answer plugin cannot intercept the platform's native email sign-up on the
server *before* the account is created. This plugin therefore enforces agreement
as a **post-authentication gate**: immediately after registration or login, a
user who is behind on a required document is blocked from using the site until
they accept the current version. This is the strongest enforcement available
purely as a plugin.

## Requirements

- Apache Answer **v1.7.1+** (the `KVStorage` plugin interface this plugin relies
  on was added in v1.7.1).

## Notes for contributors

- `go.sum` is intentionally not committed; the `answer build` toolchain resolves
  and vendors modules. Run `go mod tidy` if you build the Go module standalone.
- The current-user id is read from the gin context key `ctxUuidKey` (Answer does
  not export a helper for this from the `plugin` package). If a future Answer
  release changes that key, update `currentUserID` in `router.go`.
- Documents are stored and edited as Markdown and displayed as pre-wrapped text
  in v1; rich Markdown rendering can be layered on later.

## License

Apache-2.0. See [LICENSE](./LICENSE).
