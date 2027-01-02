# ToolsBoXWeb

A small, fast Go HTTP server by the ToolsBoXCompany for serving static websites.

ToolsBoXWeb is intentionally limited in scope to stay simple and predictable. It
serves static files, supports clean URLs for `.html` pages, protects sensitive
paths, and leaves TLS and access logging to a reverse proxy.

## Contents

- [Features](#features)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Maintenance mode](#maintenance-mode)
- [Health endpoint](#health-endpoint)
- [Serving static sites](#serving-static-sites)
- [Security](#security)
- [Caching, compression, and limits](#caching-compression-and-limits)
- [Production deployment](#production-deployment)
- [Docker](#docker)
- [Logging and privacy](#logging-and-privacy)
- [Development and releases](#development-and-releases)
- [Source layout](#source-layout)
- [Getting help and contributing](#getting-help-and-contributing)
- [Code of Conduct](#code-of-conduct)
- [License](#license)

## Features

- Static file serving without directory listings
- Clean URLs such as `/page` for `page.html`, with redirects from `.html` URLs
- Custom or built-in `404` pages
- Optional maintenance mode with a custom or built-in `503` page
- Optional `/healthz` health endpoint
- Blocking of dotfiles, `.git`, `.env`, backup files, and secret files
- Gzip compression for text responses
- In-memory caching with `ETag` and `If-None-Match` support
- Security response headers
- Runtime configuration reload on `SIGHUP`
- No request or visitor logging

## Quick start

Build and start the server:

```sh
go build ./cmd/tbxm
TBXM_CONFIG=/path/to/TBXWConfig ./tbxm
```

Place an `index.html` in each directory that should be served. A minimal
`TBXWConfig` is shown in the [Configuration](#configuration) section.

Requirements for building from source:

- Go 1.27.5 or newer, as declared in `go.mod`
- Git

## Configuration

### Configuration file

The server reads its settings from a `TBXWConfig` file. The path is taken from
`TBXM_CONFIG` when set, otherwise `/opt/tbxm/TBXWConfig` is used. The provided
`tbxm.service` sets the path explicitly:

```ini
Environment=TBXM_CONFIG=/opt/tbxm/TBXWConfig
```

Create and install the file with:

```sh
sudo install -d -m 755 /opt/tbxm
sudo install -m 755 TBXWConfig /opt/tbxm/TBXWConfig
```

`TBXWConfig` contains one `KEY=VALUE` setting per line. Blank lines and lines
starting with `#` are ignored, and values may be wrapped in single or double
quotes.

Example `TBXWConfig`:

```ini
TBXM_HOST=127.0.0.1
TBXM_PORT=8000
TBXM_ROOT=/var/www/tbxm
TBXM_ALLOW_DOTFILES=
TBXM_COMPRESSION=true
TBXM_MAINTENANCE=false
TBXM_HEALTHZ=false
```

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `TBXM_HOST` | yes | | Address to bind to |
| `TBXM_PORT` | yes | | TCP port, an integer from 1 to 65535 |
| `TBXM_ROOT` | yes | | Existing directory containing the site; `/` is rejected |
| `TBXM_ALLOW_DOTFILES` | no | empty | Comma-separated dot-prefixed names to serve, such as `.nojekyll`; `.ht*` names are rejected |
| `TBXM_COMPRESSION` | yes | | Gzip text responses for clients that accept them (`true` or `false`) |
| `TBXM_MAINTENANCE` | no | `false` | Serve a `503` maintenance page for every request (`true` or `false`) |
| `TBXM_HEALTHZ` | no | `false` | Enable the `/healthz` endpoint (`true` or `false`) |

The server refuses to start if the configuration file is missing and no valid
legacy environment configuration is available, if a required variable is
missing or empty, if an unknown setting is present, if `TBXM_PORT` is not a
valid port, or if a boolean value is not `true` or `false`. Only
`TBXM_ALLOW_DOTFILES`, `TBXM_MAINTENANCE`, and `TBXM_HEALTHZ` are optional.

### Legacy environment variables

Legacy `TBXM_*` environment variables are still accepted as a fallback when the
configuration file is missing, malformed, invalid, or incomplete. In that case
the server starts with a deprecation banner.

Environment variable configuration will be removed in approximately 6 months.
Use the `server-edition` branch if you need longer environment variable support.
If neither the file nor the environment configuration is valid, the server
refuses to start.

### Reloading configuration

Configuration is read at startup and reloaded in memory on `SIGHUP`. After
editing `/opt/tbxm/TBXWConfig`, apply the changes without restarting the
service:

```sh
sudo systemctl reload tbxm
```

The server validates the new configuration before applying it. If it is invalid,
the error is logged and the previous configuration stays active. If
`TBXM_HOST` or `TBXM_PORT` changes, the listener is rebound to the new address.

## Maintenance mode

Set `TBXM_MAINTENANCE=true` to serve a `503 Service Unavailable` page with a
`Retry-After` header for every request, regardless of the requested path or
method. The page shown is `503.html` at the site root if it exists, otherwise a
built-in default page.

The optional `/healthz` endpoint remains available during maintenance when it is
enabled.

To end maintenance, set `TBXM_MAINTENANCE=false` (or remove the setting) and
reload the configuration.

## Health endpoint

Set `TBXM_HEALTHZ=true` to enable the health endpoint. By default the variable is
not defined or is `false`, so `/healthz` does not exist.

- `GET /healthz` and `HEAD /healthz` return `200 OK`
- The response body is `OK` with `Content-Type: text/plain; charset=utf-8`
- Responses use `Cache-Control: no-store`
- Other methods return `405 Method Not Allowed`
- The endpoint stays available while maintenance mode is active
- The route takes precedence over any `healthz.html` file at the site root,
  including requests to `/healthz.html`

## Serving static sites

### Clean URLs and directories

- `/page` serves `page.html` when `page.html` exists
- `/page.html` redirects to `/page`
- `/docs` redirects to `/docs/` when the directory exists
- `/` serves `index.html` at the site root
- A directory is served through its `index.html`

Directories without an `index.html` return `404` instead of exposing a file
listing.

### Not found pages

Missing pages return `404 Not Found` and keep the requested URL without a
redirect. The page shown is `404.html` at the site root if it exists, otherwise
a built-in default page.

### HTTP methods

Only `GET` and `HEAD` are accepted. Other methods return `405 Method Not
Allowed`.

## Security

### Blocked paths

Any path segment starting with `.` returns `404`, except:

- names listed in `TBXM_ALLOW_DOTFILES`
- `.well-known`

`.git` and `.env` paths are always blocked, even if listed in
`TBXM_ALLOW_DOTFILES`. Blocked env names include `env`, `env.local`, `env-*`,
`env_*`, `*.env`, `*.env.*`, `*.env-*`, `*.env_*`, and their `~` backups.

Backup and secret files are also always blocked:

- `*~`
- `*.bak`
- `*.key`
- `*.pem`
- `*.sql`
- `id_rsa*`
- `id_dsa*`
- `id_ecdsa*`
- `id_ed25519*`

Path traversal and symlinks escaping the site root are rejected.

### Security headers

The server adds these response headers:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: SAMEORIGIN`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Content-Security-Policy: base-uri 'self'; frame-ancestors 'self'; object-src 'none'`
- `Permissions-Policy: camera=(), geolocation=(self), microphone=()`

The `Content-Security-Policy` only restricts framing, `<base>`, and plugins
(`<object>`, `<embed>`). It does not restrict scripts or styles, which depend on
the hosted site.

TLS and HSTS are intentionally left to a TLS-terminating reverse proxy. The
proxy should also redirect HTTP to HTTPS and set HSTS once HTTPS is permanently
enabled for the domain.

## Caching, compression, and limits

### HTTP caching

- HTML responses use `Cache-Control: no-cache`
- Successful non-HTML files are cached for one hour with
  `Cache-Control: public, max-age=3600`
- Error responses use `Cache-Control: no-store`

### Compression

When `TBXM_COMPRESSION=true`, text responses (HTML, CSS, JavaScript, JSON, and
SVG) are gzip-compressed for clients that accept it. Files larger than 1 MiB are
compressed on the fly with a limited number of concurrent compressions; beyond
that limit they are sent uncompressed.

### In-memory file cache

Static files up to 1 MiB are cached in memory together with their
gzip-compressed version, up to 32 MiB total, evicting the least recently used
entries. Larger files are streamed from disk.

A cache entry is invalidated when the file's modification time, size, inode, or
change time changes, so edits and atomic replacements are served on the next
request. Responses include an opaque weak `ETag` derived from the file metadata
and honor `If-None-Match` with `304 Not Modified`.

### Connection and request limits

- At most 1024 simultaneous connections
- Request headers limited to 16 KiB
- A response is dropped after 60 seconds without progress, or after one hour in
  total

## Production deployment

For production use, it is recommended to:

- bind the server to `127.0.0.1` on a port other than 80 or 443; the provided
  `tbxm.service` uses `127.0.0.1:8000`;
- put [Caddy](https://caddyserver.com) or another TLS-terminating reverse proxy
  in front, listening on 80 and 443.

Example `Caddyfile`:

```caddyfile
www.tbxm.org {
    reverse_proxy 127.0.0.1:8000
}
```

The repository includes `tbxm.service`, a hardened systemd unit that runs the
server from `/opt/tbxm/server` with `/opt/tbxm/TBXWConfig` and supports reload
with `systemctl reload tbxm`.

## Docker

Build the image locally:

```sh
docker build -t tbxm .
```

Run it with a site mounted at `/var/www/tbxm`:

```sh
docker run --rm -p 127.0.0.1:8000:8000 \
  -v /path/to/site:/var/www/tbxm:ro \
  tbxm
```

The image is based on `scratch` and runs as a non-root user (UID/GID `65532`).
The mounted site must be readable by UID `65532`.

The image ships a configuration file at `/opt/tbxm/TBXWConfig` containing:

```ini
TBXM_HOST=0.0.0.0
TBXM_PORT=8000
TBXM_ROOT=/var/www/tbxm
TBXM_ALLOW_DOTFILES=
TBXM_COMPRESSION=true
TBXM_MAINTENANCE=false
```

Mount your own configuration file over it if needed:

```sh
docker run --rm -p 127.0.0.1:8000:8000 \
  -v /path/to/site:/var/www/tbxm:ro \
  -v /path/to/TBXWConfig:/opt/tbxm/TBXWConfig:ro \
  tbxm
```

Example `compose.yaml`:

```yaml
services:
  tbxm:
    image: ghcr.io/toolsboxcompany/toolsboxweb:latest
    ports:
      - "127.0.0.1:8000:8000"
    volumes:
      - /path/to/site:/var/www/tbxm:ro
      - /path/to/TBXWConfig:/opt/tbxm/TBXWConfig:ro
    restart: unless-stopped
```

Start it with:

```sh
docker compose up -d
```

To use an image built locally instead, replace the `image` line with `build: .`.

Each release publishes the image to the GitHub Container Registry as
`ghcr.io/toolsboxcompany/toolsboxweb`, tagged with the release tag, plus `latest`
for stable releases.

## Logging and privacy

The server does **not** log HTTP requests, URLs, client IP addresses, user
agents, referrers, or other visitor activity. Logs are limited to startup,
shutdown, and operational errors.

File errors (`403` and `500`) are logged at most once a minute without the
requested path. A reverse proxy or hosting platform may have its own access
logs; disable those separately if visitor-level logging is not desired.

## Development and releases

Run the checks from the repository root:

```sh
go test ./...
go vet ./...
go build ./cmd/tbxm
```

The CI workflow runs tests and `go vet` for pushes and pull requests.

Releases are created manually by running the `Create Release` workflow from
`main` or `server-edition`, providing a release name, a tag (for example
`v1.0.0` or `v1.0.0-beta.1`), and whether it is a pre-release. The workflow
creates the tag on the selected commit, generates a categorized changelog, and
builds and publishes the Docker image to GHCR.

For a pre-release, the changelog covers all commits since the latest release
(pre-release or stable). For a stable release, it covers all commits since the
latest stable release, including changes that shipped in pre-releases in
between.

Each release ships `checksums.txt` and a signed build provenance attestation. To
verify a downloaded binary:

```sh
sha256sum -c checksums.txt
gh attestation verify server --repo ToolsBoXCompany/ToolsBoXWeb
```

## Source layout

- `cmd/tbxm`: executable entry point
- `internal/config`: `TBXWConfig` parsing, legacy environment fallback, and
  validation
- `internal/server`: HTTP listener, limits, timeouts, logging, and graceful
  shutdown
- `internal/web`: composition of the website handler
- `internal/web/urls`: clean URLs and `.html` redirects
- `internal/web/security`: path filtering and security headers
- `internal/web/files`: static files without directory listings
- `internal/web/maintenance`: maintenance page and its embedded default
- `internal/web/health`: optional `/healthz` endpoint
- `internal/web/cache`: HTTP cache policy
- `internal/web/compress`: gzip compression
- `internal/web/*_test.go`: integration tests grouped by web feature

## Getting help and contributing

- **Ideas and questions:** [GitHub Discussions](https://github.com/ToolsBoXCompany/ToolsBoXMachine/discussions) on `ToolsBoXCompany/ToolsBoXMachine`
- **Bugs:** [Issues](https://github.com/ToolsBoXCompany/ToolsBoXWeb/issues) on `ToolsBoXCompany/ToolsBoXWeb`
- **Fixes and features:** [Pull requests](https://github.com/ToolsBoXCompany/ToolsBoXWeb/pulls) on `ToolsBoXCompany/ToolsBoXWeb`
- **Security reports:** email [security@tbxm.org](mailto:security@tbxm.org) or use the [Security tab](https://github.com/ToolsBoXCompany/ToolsBoXWeb/security) of `ToolsBoXCompany/ToolsBoXWeb`

See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md), version 2.1.

## License

Released into the public domain under the [Unlicense](LICENSE).
