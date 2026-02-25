# k3d-with-cicd

## Overview

**k3d-with-cicd** provides a local Kubernetes development using [k3d](https://github.com/k3d-io/k3d) and a CI/CD pipeline. The repository enables rapid iteration, build, lint, test, and containerization for backend and frontend applications, coupled with manifest management for GitOps-style deployments. It leverages [GitLab CI](https://docs.gitlab.com/ee/ci/) pipelines for automation.

## Features

- **k3d Cluster Bootstrap**: Easily spin up a local k3d cluster with custom configuration (`k3d/config.yaml`) including load balancer, registry, port mappings, and manifest injection.
- **CI/CD Automation**: 
  - Linting for Dockerfiles, backend (Go), and frontend (HTML/ESLint).
  - Backend unit testing (Go).
  - Container builds using Kaniko with caching for backend & frontend.
  - Automatic update of Kubernetes/Helm manifests after builds (tag/image updates).
- **Multi-layer Project Structure**: 
  - `app/backend`, `app/frontend`: Core application code.
  - `argo/manifests`: Helm values and deployment manifests.
  - `ci-dockerfiles`: Dockerfile templates for CI jobs.
  - `k3d/manifests`: Cluster manifest injection.
- **Self-hosted Registry**: Local registry set up for image builds and caching.
- **Sealed secrets**: Encrypted secrets are a good practice fot GitOps.

## Repository Structure

```
.
├── .gitignore
├── .gitlab-ci.yml       # main CI/CD pipeline definition
├── README.md
├── app/
│   ├── backend/         # Go backend service
│   └── frontend/        # Frontend application (HTML, ESLint)
├── argo/
│   ├── apps/
│   ├── bootstrap/
│   └── manifests/       # Helm values/manifests
├── ci-dockerfiles/
│   ├── backend-linter/
│   ├── build-dockerfiles.sh
│   ├── docker-linter/
│   ├── frontend-linter/
│   └── gitlab-runner-helper/
├── k3d/
│   ├── config.yaml      # k3d cluster config
│   └── manifests/
```

## k3d Cluster Configuration

See [`k3d/config.yaml`](https://github.com/dottox/k3d-with-cicd/blob/main/k3d/config.yaml):

- 1 server, 1 agent node
- Rancher K3s image
- Load balancer with ports (80, 443, 9000:30080)
- Local registry (`registry:5000`) for CI image builds
- Custom manifests mounting (`k3d/manifests`)

## CI/CD Pipeline

See [`/.gitlab-ci.yml`](https://github.com/dottox/k3d-with-cicd/blob/main/.gitlab-ci.yml):

- **stages**: lint → test → build → manifests-update
- **Linting**: Dockerfiles, frontend, backend
- **Testing**: Backend unit tests (Go)
- **Building**: Kaniko builds for backend & frontend containers. Artifacts propagate build tags.
- **Manifest Update**: Helm values.yaml/image tags update & version bumping.
- **Registry & Caching**: Supports build caching for faster CI runs.

