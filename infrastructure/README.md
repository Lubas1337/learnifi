# Infrastructure

External dependencies for the Lubax backend service.

## Structure

```
infrastructure/
├── helm/           # Values for official Helm charts
│   ├── postgres/   # bitnami/postgresql
│   ├── redis/      # bitnami/redis
│   └── nats/       # nats/nats
├── k8s/            # Raw K8s manifests (alternative to Helm)
│   ├── namespace.yaml
│   ├── postgres/
│   ├── redis/
│   └── nats/
└── docker-compose/ # Local development stack
```

## Helm (recommended for production)

```bash
# Add repos
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo add nats https://nats-io.github.io/k8s/helm/charts/
helm repo update

# Install
helm install postgres bitnami/postgresql -f helm/postgres/values.yaml -n lubax --create-namespace
helm install redis bitnami/redis -f helm/redis/values.yaml -n lubax
helm install nats nats/nats -f helm/nats/values.yaml -n lubax
```

## K8s manifests (alternative)

```bash
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/postgres/
kubectl apply -f k8s/redis/
kubectl apply -f k8s/nats/
```

## Local development

```bash
docker compose -f docker-compose/docker-compose.yml up -d
```

The API will be available at `http://localhost:8080`.
