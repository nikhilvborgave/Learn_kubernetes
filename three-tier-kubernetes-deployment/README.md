# Three-Tier Application Deployment on Kubernetes

## 1. Project Overview

This project demonstrates the deployment of a three-tier web application on Kubernetes using a containerized frontend, backend, and database.

The application consists of:
- **Frontend:** Nginx serving the web application.
- **Backend:** Go-based REST API.
- **Database:** PostgreSQL for persistent data storage.

The application components are deployed as separate Kubernetes workloads and communicate through Kubernetes Services.

The project focuses on understanding Kubernetes deployments, services, configuration management, secrets, persistent storage, and horizontal pod autoscaling.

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
```

## 3. Technology Stack

| Component | Technology |
|---|---|
| Frontend | HTML, JavaScript, Nginx |
| Backend | Go |
| Database | PostgreSQL |
| Containerization | Docker |
| Container Registry | Docker Hub |
| Orchestration | Kubernetes |
| Local Kubernetes Environment | Minikube |
| Storage | PersistentVolume and PersistentVolumeClaim |
| Autoscaling | Horizontal Pod Autoscaler |

## 4. Repository Structure

```text
three-tier-kubernetes-deployment/
├── .gitignore
├── README.md
│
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
└── deployment/
    ├── docker/
    │   ├── backend/
    │   │   └── Dockerfile
    │   └── frontend/
    │       └── Dockerfile
    │
    └── kubernetes-deployment/
        ├── backend-deployment.yaml
        ├── backend-hpa.yaml
        ├── backend-service.yaml
        ├── database-configmap.yaml
        ├── database-deployment.yaml
        ├── database-init-configmap.yaml
        ├── database-pv.yaml
        ├── database-pvc-dynamic.yaml
        ├── database-pvc.yaml
        ├── database-secret.yaml
        ├── database-service.yaml
        ├── frontend-deployment.yaml
        └── frontend-service.yaml
```

## 5. Docker Images

The application images are available on Docker Hub.

| Component | Docker Image |
|---|---|
| Frontend | `nikhilborgave/3_tier_application_project_frontend:v3` |
| Backend | `nikhilborgave/3_tier_application_project_backend:v2` |

### Build images

Run these commands from the project root:

```bash
docker build -t nikhilborgave/3_tier_application_project_frontend:v3 ./deployment/docker/frontend

docker build -t nikhilborgave/3_tier_application_project_backend:v2 ./deployment/docker/backend
```

### Push images

```bash
docker push nikhilborgave/3_tier_application_project_frontend:v3

docker push nikhilborgave/3_tier_application_project_backend:v2
```

## 6. Kubernetes Components

### Frontend
- Deployed using a Kubernetes Deployment.
- Exposed through a LoadBalancer Service.
- Serves the frontend application using Nginx.

### Backend
- Deployed using a Kubernetes Deployment.
- Exposed internally through a ClusterIP Service.
- Communicates with PostgreSQL through the database Service.
- Uses a Horizontal Pod Autoscaler for scaling.

### Database
- PostgreSQL is deployed using a Kubernetes Deployment.
- Exposed internally through a Kubernetes Service.
- Uses ConfigMaps for database configuration and initialization scripts.
- Uses Secrets for database credentials.
- Uses PersistentVolume and PersistentVolumeClaim for persistent storage.

## 7. Persistent Storage Approaches

Two Kubernetes storage provisioning approaches were tested.

### Static provisioning

Files:
- `database-pv.yaml`
- `database-pvc.yaml`

A PersistentVolume is created manually, followed by a PersistentVolumeClaim that requests storage from the available PersistentVolume.

**This is the approach referenced by the current database Deployment**, which uses:

```yaml
persistentVolumeClaim:
  claimName: database-pvc
```

### Dynamic provisioning

File:
- `database-pvc-dynamic.yaml`

A PersistentVolumeClaim requests storage through a StorageClass. Kubernetes provisions the PersistentVolume automatically when supported by the configured storage provisioner.

Both approaches were tested as part of this project.

## 8. Prerequisites

Install the following tools before deploying the application:

- Docker
- Minikube
- kubectl
- Git

A Kubernetes cluster must be running before applying the manifests.

## 9. Deployment Instructions

### Step 1: Start Minikube

```bash
minikube start
```

Verify the cluster:

```bash
kubectl get nodes
```

### Step 2: Deploy the database

Navigate to the Kubernetes manifests directory:

```bash
cd deployment/kubernetes-deployment
```

Apply the database configuration:

```bash
kubectl apply -f database-configmap.yaml
kubectl apply -f database-secret.yaml
kubectl apply -f database-init-configmap.yaml
```

Create persistent storage using the static provisioning manifests:

```bash
kubectl apply -f database-pv.yaml
kubectl apply -f database-pvc.yaml
```

Deploy PostgreSQL:

```bash
kubectl apply -f database-deployment.yaml
kubectl apply -f database-service.yaml
```

### Step 3: Deploy the backend

```bash
kubectl apply -f backend-deployment.yaml
kubectl apply -f backend-service.yaml
```

Apply the Horizontal Pod Autoscaler:

```bash
kubectl apply -f backend-hpa.yaml
```

### Step 4: Deploy the frontend

```bash
kubectl apply -f frontend-deployment.yaml
kubectl apply -f frontend-service.yaml
```

### Step 5: Access the frontend

Since the frontend Service uses the LoadBalancer type, run:

```bash
minikube tunnel
```

Keep the tunnel process running in a separate terminal.

Check the frontend Service:

```bash
kubectl get svc
```

Access the application using the external IP assigned to the frontend LoadBalancer Service.

## 10. Useful Kubernetes Commands

### Check deployments

```bash
kubectl get deployments
```

### Check pods

```bash
kubectl get pods -o wide
```

### Check services

```bash
kubectl get services
```

### Check persistent volumes

```bash
kubectl get pv
```

### Check persistent volume claims

```bash
kubectl get pvc
```

### Check Horizontal Pod Autoscaler

```bash
kubectl get hpa
```

### Check pod logs

```bash
kubectl logs <pod-name>
```

### Describe a pod

```bash
kubectl describe pod <pod-name>
```

### Delete application resources

```bash
kubectl delete -f .
```

Run the deletion command from the Kubernetes manifests directory. It deletes resources defined by the YAML files in that directory.

## 11. Key Learning Outcomes

Through this project, I explored and implemented:

- Containerization of a three-tier application using Docker.
- Deployment of application components using Kubernetes Deployments.
- Internal application communication using Kubernetes Services.
- External application access using a LoadBalancer Service.
- Configuration management using ConfigMaps.
- Credential management using Kubernetes Secrets.
- Persistent storage using PersistentVolumes and PersistentVolumeClaims.
- Static and dynamic volume provisioning.
- Application scaling using Horizontal Pod Autoscaler.
- Deploying and troubleshooting workloads in Minikube.

## 12. Future Improvements

Potential extensions to this project include:

- Deploying the application on Amazon EKS.
- Implementing CI/CD automation.
- Integrating Prometheus and Grafana for monitoring.
- Implementing centralized logging.