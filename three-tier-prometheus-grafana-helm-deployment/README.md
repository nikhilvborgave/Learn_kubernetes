# Three-Tier Application Deployment Using Helm, Prometheus and Grafana

## 1. Project Overview

This project demonstrates the deployment of a containerized three-tier application on Kubernetes using Helm.

The application consists of three components:

- **Frontend:** Nginx serving the web application.
- **Backend:** Go-based REST API.
- **Database:** PostgreSQL for persistent data storage.

Instead of managing individual Kubernetes manifests manually, a custom Helm chart is used to package and deploy the application components.

Prometheus is configured to collect application metrics, while Grafana is configured to visualize the collected metrics through dashboards.

The project focuses on Helm chart development, Kubernetes application deployment, configuration management, persistent storage, application health checks, and monitoring.

## 2. Architecture

```text
                    User / Browser
                          |
                          v
                Frontend LoadBalancer
                          |
                          v
                    Frontend Pods
                       (Nginx)
                          |
                          v
                    Backend Service
                          |
                          v
                     Backend Pods
                       (Go API)
                          |
                          v
                    Database Service
                          |
                          v
                   PostgreSQL Pod
                          |
                          v
                   Persistent Storage


              Monitoring Architecture

                Backend /metrics
                       |
                       |
              Frontend Exporter /metrics
                       |
                       v
                    Prometheus
                       |
                       v
                     Grafana
                       |
                       v
                 Monitoring Dashboards
```

## 3. Technology Stack

| Component | Technology |
|---|---|
| Frontend | HTML, JavaScript, Nginx |
| Backend | Go |
| Database | PostgreSQL |
| Containerization | Docker |
| Container Registry | Docker Hub |
| Container Orchestration | Kubernetes |
| Local Kubernetes Environment | Minikube |
| Application Packaging | Helm |
| Metrics Collection | Prometheus |
| Metrics Visualization | Grafana |
| Persistent Storage | PersistentVolumeClaim |

## 4. Repository Structure

```text
three-tier-prometheus-grafana-helm-deployment/
│
├── .gitignore
├── application/
│   ├── backend/
│   │   ├── go.mod
│   │   ├── go.sum
│   │   └── main.go
│   │
│   ├── database/
│   │   └── sql.init
│   │
│   └── frontend/
│       ├── app.js
│       ├── index.html
│       └── nginx.conf
│
├── deployment/
│   ├── docker/
│   │   ├── backend/
│   │   │   └── Dockerfile
│   │   └── frontend/
│   │       └── Dockerfile
│   │
│   └── kubernetes-deployment/
│       ├── backend-deployment.yaml
│       ├── backend-hpa.yaml
│       ├── backend-service.yaml
│       ├── database-configmap.yaml
│       ├── database-deployment.yaml
│       ├── database-init-configmap.yaml
│       ├── database-pv.yaml
│       ├── database-pvc-dynamic.yaml
│       ├── database-pvc.yaml
│       ├── database-secret.yaml
│       ├── database-service.yaml
│       ├── frontend-deployment.yaml
│       └── frontend-service.yaml
│
└── helm-learning/
    ├── grafana-values.yaml
    ├── prometheus-values.yaml
    │
    └── mychart/
        ├── Chart.yaml
        ├── values.yaml
        ├── rendered.yaml
        │
        └── templates/
            ├── backend-deployment.yaml
            ├── backend-service.yaml
            ├── database-configmap.yaml
            ├── database-deployment.yaml
            ├── database-init-configmap.yaml
            ├── database-pvc.yaml
            ├── database-secret.yaml
            ├── database-service.yaml
            ├── frontend-deployment.yaml
            └── frontend-service.yaml
```

## 5. Helm Chart

A custom Helm chart is maintained under `helm-learning/mychart`.

### Chart metadata

- Chart name: `three-tier-app-helm-chart`
- Chart version: `1.0.1`
- Application version: `2.0`
- Chart type: `application`

### Chart components

The custom chart contains templates for:

**Frontend**
- Frontend Deployment
- Frontend Service

**Backend**
- Backend Deployment
- Backend Service

**Database**
- PostgreSQL Deployment
- Database Service
- Database ConfigMap
- Database initialization ConfigMap
- Database Secret
- PersistentVolumeClaim

### Values configuration

The `values.yaml` file centralizes configurable parameters, including:

- Replica counts
- Container image repositories and tags
- Image pull policies
- Container ports
- Service types and ports
- Resource requests
- Liveness probes
- Database configuration
- Database credentials
- Persistent storage configuration

This allows deployment configurations to be changed without modifying the underlying templates.

## 6. Application Configuration

### Frontend

- Uses Nginx to serve the frontend application.
- Configured with two replicas.
- Exposed through a LoadBalancer Service.
- Uses Docker Hub image `nikhilborgave/3_tier_application_project_frontend:v3`.

### Backend

- Developed using Go.
- Configured with two replicas.
- Exposed internally through a ClusterIP Service.
- Uses Docker Hub image `nikhilborgave/3_tier_application_project_backend:v2`.
- Configured with CPU and memory requests.
- Includes an HTTP liveness probe using the `/health` endpoint.

### Database

- Uses PostgreSQL 14 Alpine.
- Configured with one replica.
- Uses ConfigMaps for database configuration and initialization scripts.
- Uses Kubernetes Secrets for database credentials.
- Uses PersistentVolumeClaim for persistent storage.

## 7. Prometheus Configuration

Prometheus is configured to collect application metrics through scrape configurations.

The configuration defines two scrape targets:

| Target | Metrics endpoint | Port |
|---|---|---|
| Backend | `/metrics` | 3000 |
| Frontend exporter | `/metrics` | 9113 |

The configured scrape interval is 15 seconds.

Backend target:

```text
backend.default.svc.cluster.local:3000
```

Frontend exporter target:

```text
frontend-exporter.default.svc.cluster.local:9113
```

Prometheus collects metrics from these endpoints for monitoring and querying.

## 8. Grafana Configuration

Grafana is configured to use Prometheus as its default data source.

### Data source

```text
Name: Prometheus
Type: Prometheus
Access: Proxy
URL: http://prometheus-server.monitoring.svc.cluster.local
```

### Persistence

Grafana uses a PersistentVolumeClaim with:

- Storage class: `standard`
- Access mode: `ReadWriteOnce`
- Storage size: `1Gi`

### Credentials

Grafana administrator credentials are provided through an existing Kubernetes Secret named `grafana-admin`.

The username and password are referenced through the `admin-user` and `admin-password` keys.

## 9. Deployment and Validation

### Helm chart validation

Validate the custom chart:

```bash
helm lint ./helm-learning/mychart
```

Render Kubernetes manifests from the chart:

```bash
helm template three-tier-app ./helm-learning/mychart
```

Deploy or upgrade the application:

```bash
helm upgrade --install three-tier-app ./helm-learning/mychart
```

### Check Helm releases

```bash
helm list -A
```

### Check Kubernetes workloads

```bash
kubectl get deployments,pods,services -A
```

### Check persistent storage

```bash
kubectl get pv,pvc -A
```

### Check monitoring workloads

```bash
kubectl get pods -n monitoring
```

### Inspect application logs

```bash
kubectl logs <pod-name>
```

## 10. Key Learning Outcomes

Through this project, I explored and implemented:

- Creating and maintaining custom Helm charts.
- Converting Kubernetes manifests into reusable Helm templates.
- Managing deployment configurations through `values.yaml`.
- Validating Helm charts using `helm lint`.
- Rendering Kubernetes manifests using `helm template`.
- Deploying and upgrading applications using Helm.
- Configuring application health checks and resource requests.
- Managing PostgreSQL configuration, credentials, and persistent storage.
- Configuring Prometheus scrape targets for application metrics.
- Configuring Grafana with Prometheus as a data source.
- Understanding the integration of application deployment and monitoring.

## 11. Future Improvements

Potential extensions to this project include:

- Deploying the application on Amazon EKS.
- Integrating Jenkins or GitHub Actions for Helm-based CI/CD.
- Adding alerting rules for application and infrastructure metrics.
- Implementing centralized logging.