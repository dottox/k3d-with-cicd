#!/bin/bash
set -e

REGISTRY="localhost:5000"

# backend linter
docker build -t ${REGISTRY}/backend-linter:latest backend-linter

docker push ${REGISTRY}/backend-linter:latest

# frontend linter
docker build -t ${REGISTRY}/frontend-linter:latest frontend-linter

docker push ${REGISTRY}/frontend-linter:latest

# docker linter
docker build -t ${REGISTRY}/docker-linter:latest docker-linter

docker push ${REGISTRY}/docker-linter:latest

# gitlab runner helper
docker build -t ${REGISTRY}/gitlab-runner-helper:latest gitlab-runner-helper

docker push ${REGISTRY}/gitlab-runner-helper:latest

# golang latest
docker pull golang:latest

docker tag golang:latest ${REGISTRY}/golang:latest

docker push ${REGISTRY}/golang:latest

# kaniko executor
# TODO: Use this https://github.com/chainguard-forks/kaniko
docker pull gcr.io/kaniko-project/executor:debug

docker tag gcr.io/kaniko-project/executor:debug ${REGISTRY}/kaniko-executor:debug

docker push ${REGISTRY}/kaniko-executor:debug