# Octo-Manager

[![CI/CD Pipeline](https://github.com/jorgebaptista/octo-manager/actions/workflows/pipeline.yaml/badge.svg)](https://github.com/jorgebaptista/octo-manager/actions/workflows/pipeline.yaml)

Octo-Manager is a REST API service written in Go that allows users to create, destroy, and list GitHub repositories, as well as list open pull requests for a specific repository.

## Features

Octo-Manager provides endpoints to:

- Create GitHub repositories.
- Delete GitHub repositories.
- List GitHub repositories.
- List open pull requests for a given repository with an optional limit.

## Setup Instructions

### Prerequisites

- Go 1.26.0 or later
- GitHub Token with repo permissions
- Docker
- Minikube
- Kubectl

### Environment Variables

Create a `.env` file in the project root:

```plaintext
GITHUB_TOKEN=your_github_token
GITHUB_OWNER=your_github_owner
```

## Running Locally

1. **Build the Docker Image:**

```bash
docker build -t jorgebaptista/octo-manager:latest .
```

2. **Run the Docker Container:**

```bash
docker run --rm --env-file .env -p 127.0.0.1:8080:8080 jorgebaptista/octo-manager:latest
```

3. **Access the API:** Open `http://localhost:8080/repos` in your browser.

## Deploying to Kubernetes (Minikube)

Start Minikube with `minikube start` and check that `kubectl config current-context` points to the intended cluster. In the deployment namespace, provision the `octo-manager-secret` Secret with the `token` and `owner` keys required by the [deployment](k8s/deployment.yaml). Kubernetes does not read the local `.env` file.

1. **Push the Docker Image to Docker Hub:**

```bash
docker login
docker push jorgebaptista/octo-manager:latest
```

2. **Apply Kubernetes Manifests:**

```bash
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
```

3. **Access the Service:**

```bash
minikube service octo-manager
```

## API Endpoints

- **Create a Repo:** `POST /repos`

Request Body (JSON): `{"name": "new-repo-name"}`

- **Delete a Repo:**
`DELETE /repos/:name`

Path parameter `:name` is the repository name.

- **List Repository Names:**
`GET /repos`

Returns the first page of repository names visible to the authenticated user, without filtering by `GITHUB_OWNER`.

- **List Pull Requests:**
`GET /repos/:name/pulls`

Path parameter `:name` is the repository name.
Optional query parameter `?n=x` to limit the number of PRs.

## Testing

### Unit Tests

Run unit tests for the GitHub client:

```bash
go test ./tests/unit -v
```

### Integration Tests

Run integration tests for the API endpoints:

```bash
go test ./tests/integration -v
```

## CI/CD Pipeline

GitHub Actions workflows are set up to:

1. **Lint**: Run `golangci-lint`.
2. **Security**: Run `gosec`.
3. **Unit Tests**: Execute unit tests.
4. **Integration** Tests: Execute integration tests.
5. **Build**: Build the Docker image. Push it to Docker Hub on pushes to `main`.
6. **Deploy**: On pushes to `main`, the [workflow](.github/workflows/pipeline.yaml) starts a temporary Minikube cluster on the hosted runner, applies the manifests and waits for the pods to be ready.
