# Foehn ☁️

**Foehn** is a lightweight, **self-hostable Platform-as-a-Service** (PaaS) designed to simplify the deployment of applications directly 
from Git repositories. It automates **source code cloning**, **container builds**, **port management**, and **reverse proxy routing**, 
providing a seamless automated deployment experience on **local machine** or **private server**.

## Architecture

### Control Plane
- **foehnd**: A background daemon written in Go. It acts as the orchestrator, exposing a REST API to manage the lifecycle of applications.

### Data plane
- **Builder**: Powered by Docker, responsible for building images from source code and managing isolated application containers.
- **Proxy**: Powered by Caddy Server, responsible for dynamic routing and reverse proxying without requiring server restarts.

## Requirements

- [Go](https://go.dev/doc/install) 1.22+
- Docker installed and running
- Access to the Docker socket (`/var/run/docker.sock`)
- Caddy Server installed and running with API listening on port 2019 

## Getting Started

### Start the Data Plane
```bash
# Start Caddy with the base configuration file in the project
caddy run --config Caddyfile
```

### Start the Daemon
```bash
# Start the foehn daemon
# It listens for incoming HTTP requests on local port 4805
go run cmd/foehnd/main.go
```

## REST API Reference

### Deploy an application
- **Endpoint**: `POST /api/v1/apps`
- **Header**: `Content-Type: application/json`
#### **Request body**:
```json
{
  "url": "https://github.com/username/repository.git"
}
```
#### **Success Response** (201 Created):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "url": "app-123e4567-e89b-12d3-a456-426614174000.foehn.localhost"
}
```

### Destroy an application
- **Endpoint**: `DELETE /api/v1/apps/{id}`
- **Path param**: `id` (App ID returned during deployment)

#### Success Response (204 No Content):
```
No body is returned
```

## Roadmap

Foehn is still a work in progress. Here is what remains to be implemented. Items marked **(MVP)** are the minimum needed to run Foehn on a server.

### CLI
- [ ] Configurable daemon address (persistent `--daemon` flag, `FOEHN_URL` environment variable)
- [ ] Errors returned to Cobra (`RunE`) instead of `log.Fatal`
- [ ] HTTP client timeout
- [ ] **(MVP)** `foehn ls`: list deployed applications
- [ ] `foehn logs <app-id>`: show (and follow) an application's logs
- [ ] **(MVP)** `foehn redeploy <app>`: rebuild an application from its latest commit

### Daemon & API
- [ ] JSON error responses with meaningful status codes (e.g. `404` for an unknown app)
- [ ] **(MVP)** Detect build failures from the Docker build stream and report the real error
- [ ] Remove intermediate build containers (`Remove` / `ForceRemove` build options)
- [ ] Remove the application image when an app is destroyed
- [ ] Asynchronous deployments, with a status and build logs the CLI can follow
- [ ] Graceful shutdown
- [ ] **(MVP)** Configuration file or flags (API port, Caddy admin URL, base domain)

### Persistence & reliability
- [ ] **(MVP)** Store application state (SQLite)
- [ ] **(MVP)** Restore Caddy routes when the daemon starts
- [ ] **(MVP)** Container restart policy, so apps come back after a reboot
- [ ] **(MVP)** Stable application identity (a name), so an app can be updated instead of redeployed under a new ID

### Security
- [ ] API authentication (token)
- [ ] **(MVP)** Listen on localhost only by default
- [ ] **(MVP)** Bind container ports to `127.0.0.1` or a dedicated Docker network, so apps are only reachable through the proxy

### Features
- [ ] **(MVP)** Environment variables and secrets per app
- [ ] Branch selection and private repositories (token or SSH key)
- [ ] **(MVP)** Custom domains with automatic HTTPS (Caddy)
- [ ] Git webhooks to redeploy on push
- [ ] Zero-downtime updates (start new container, health check, switch route, stop old one)
- [ ] Persistent volumes
- [ ] Builds without a Dockerfile (Nixpacks or buildpacks)

### Project
- [ ] Tests (`httptest` for the API client, interfaces to mock Docker in the orchestrator)
- [ ] Align the Go version between `go.mod`, the CI and this README
- [ ] **(MVP)** systemd unit for `foehnd`
- [ ] Binary releases (GoReleaser)

## License

This project is licensed under the **Apache License 2.0**.