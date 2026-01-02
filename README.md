# hephaestus
An image processor 

## Local Development Setup
Local development is streamlined using **scripts** and the **Makefile**, making it easy to set up, run, and clean your environment.

---

### Quick Start

Get up and running with your local development environment in just a few commands:

```bash
# 1. Install Go dependencies
make install

# 2. Install Air (for live-reloading dev mode)
make install-air

# 3. Setup local development infrastructure
make up

# 4. Start development servers
make dev-api       # API server
make dev-worker    # Worker process
```

> Optional: To clean everything and start fresh later:
>
> ```bash
> make down       # Cleanup dev infra
> make clean      # Cleanup build artifacts
> make rebuild    # Rebuild all binaries
> ```

---

### Local Development

#### **Install Dependencies**

Install Go dependencies:

```bash
make install
```

Install **Air** for live-reloading dev mode (if not already installed):

```bash
make install-air
```


#### **Setup Local Infrastructure**

**Prerequisites:**

* Docker
* Python 3 (required for `./scripts/setup-dev-infra.sh`)

> **Note:** On macOS, the default `python` may point to Python 2. If necessary, update the script to use `python3`.

**Commands:**

* Start a fresh infra setup:

```bash
make up
```

* Restart infra (cleanup + setup):

```bash
make restart-dev
```

* Cleanup infra:

```bash
make down
```

#### **Development Mode**

Start the applications with live reloading using **Air**:

```bash
make dev-api     # Start API in dev mode
make dev-worker  # Start Worker in dev mode
```

#### **Build Applications**

Build all applications:

```bash
make build
```

Build individually:

```bash
make build-api     # Build API binary
make build-worker  # Build Worker binary
```

#### **Cleanup**

Remove build artifacts and temporary files:

```bash
make clean
```

Clean and rebuild everything:

```bash
make rebuild
```