# Hephaestus

Hephaestus is a general-purpose image processor. Give it images and instructions, and it returns the results. You can inspect images, resize or crop them, rotate them, or convert them to another format.

- **CLI** processes local images one at a time or in batches. It also works in CI.
- **API** handles image uploads and generates previews over HTTP.
- **Worker** reads background image jobs from Pub/Sub. Image processing in the worker is still in development.

## Installation

### CLI

Download the binary for your operating system and processor from [GitHub Releases](https://github.com/soumil4561/hephasteus/releases).

| Operating system | Downloads |
| --- | --- |
| Linux | `hephaestus-linux-amd64` or `hephaestus-linux-arm64` |
| macOS | `hephaestus-darwin-amd64` for Intel or `hephaestus-darwin-arm64` for Apple Silicon |
| Windows | `hephaestus-windows-amd64.exe` or `hephaestus-windows-arm64.exe` |

On Linux or macOS, give the downloaded file execute permission. This example uses the Linux amd64 binary.

```sh
mv ./hephaestus-linux-amd64 ./hephaestus
chmod +x ./hephaestus
./hephaestus --help
```

On Windows, run the downloaded `.exe` from PowerShell.

### API and worker

Docker releases are planned. You can run both from source using the local development steps below.

## CLI usage

```sh
./hephaestus -o photo.webp photo.png
./hephaestus info photo.png
./hephaestus -o dist/ -f webp 'assets/*.png'
```

For a whole directory tree, use `batch`. It finds PNG, JPEG, and WebP images and preserves their folder layout.

```sh
./hephaestus batch --input-dir assets --output-dir public/images --config images.json -j 4
```

The optional `images.json` sets defaults and overrides for individual images.

```json
{
  "defaults": { "format": "webp", "quality": 75 },
  "overrides": {
    "projects/forge/hero.png": { "quality": 90 }
  }
}
```

Use paths relative to `--input-dir` in the overrides. In this example, `assets/projects/forge/hero.png` becomes `public/images/projects/forge/hero.webp` at quality 90. Both batch modes continue processing the other images if one fails, then exit with an error.

## Local development

Use Go 1.26 and Make. Building the CLI or API also needs a C compiler such as GCC or Clang. The API needs Docker with Compose, and the worker needs Docker and Python 3.

### CLI

```sh
make build-cli
./bin/cli --help
```

### API

Start PostgreSQL and MinIO and wait for the database migrations to finish. Load the example settings and use the credentials from `docker-compose.yml`.

```sh
make compose-up
docker compose wait migrations
set -a
. ./.env.example
set +a
export DB_USER=hephaestus_rw_user DB_PASSWORD=hephaestus DB_NAME=hephaestus
export S3_ENDPOINT=http://localhost:9000
go run ./cmd/api
```

The API listens at `http://localhost:8080`. Run `make compose-down` when you finish.

### Worker

```sh
make up
PUBSUB_EMULATOR_HOST=localhost:8085 go run ./cmd/worker
```

`make up` starts and seeds the local Pub/Sub emulator. Run `make down` when you finish.

### Tests

Run `go test ./cmd/cli ./internal/transforms` for the CLI and image transforms. Run `make test` for the full suite, which uses Docker for the queue tests.
