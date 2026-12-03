## Jenkins CI/CD Pipeline

This project uses Jenkins to automate the build, validation, publishing, and deployment of a three-tier application.

### CI/CD Architecture

```text
                  GitHub
                     |
                     v
                  Jenkins
                     |
              Checkout Source
                     |
                     v
             Build Docker Images
               /           \
              v             v
          Backend        Frontend
              \             /
               \           /
                     |
                     v
             Docker Image Verification
                     |
                     v
              Push to Docker Hub
                     |
                     v
                 Helm Lint
                     |
                     v
                Helm Deploy
                     |
                     v
              Minikube Cluster
                     |
                     v
             Rollout Verification
```

### Tools and Components

| Component | Purpose |
|---|---|
| Jenkins | CI/CD pipeline orchestration |
| GitHub | Source code and Jenkinsfile repository |
| Docker Desktop | Docker image build engine |
| Docker Hub | Container image registry |
| Helm | Kubernetes application deployment |
| kubectl | Kubernetes cluster interaction |
| Minikube | Local Kubernetes environment |

### Jenkinsfile Location

The pipeline definition is maintained at:

```text
deployment/
└── jenkins/
    └── Jenkinsfile
```

### Pipeline Stages

**1. Checkout**

Retrieves the application source code and Jenkinsfile from GitHub.

**2. Build**

Builds the frontend and backend Docker images using their respective Dockerfiles and build contexts.

Images:

```text
nikhilborgave/3_tier_application_project_backend:v2

nikhilborgave/3_tier_application_project_frontend:v3
```

**3. Docker Image Verification**

Uses `docker image inspect` to verify that both images were successfully created.

**4. Docker Image Push**

Authenticates with Docker Hub using Jenkins Credentials and pushes the application images to their respective repositories.

**5. Helm Lint**

Validates the Helm chart before deployment.

```powershell
helm lint helm-learning/mychart
```

**6. Helm Deploy**

Uses `helm upgrade --install` to deploy or upgrade the application on Minikube.

```powershell
helm upgrade --install release-1.0.1 helm-learning/mychart --set backend.image.tag=v2 --set frontend.image.tag=v3
```

**7. Rollout Verification**

Uses kubectl to verify the rollout status of the frontend, backend, and database deployments.

```powershell
kubectl rollout status deployment/frontend --timeout=180s
kubectl rollout status deployment/backend --timeout=180s
kubectl rollout status deployment/database --timeout=180s
```

### Jenkins Job Configuration

The Jenkins job is configured as a Pipeline using Pipeline script from SCM.

| Configuration | Value |
|---|---|
| Job name | `three-tier-app-cicd` |
| Pipeline type | Pipeline script from SCM |
| SCM | Git |
| Repository | `https://github.com/nikhilvborgave/Learn_kubernetes.git` |
| Branch | `*/main` |
| Script Path | `three-tier-jenkins-pipeline/deployment/jenkins/Jenkinsfile` |

### Jenkins Credentials

Docker Hub authentication is configured through Jenkins Credentials.

| Setting | Value |
|---|---|
| Credential type | Username with password |
| Credential ID | `dockerhub-credentials` |
| Username | Docker Hub username |
| Password | Docker Hub access token |

The pipeline uses the Jenkins Credentials Binding mechanism to access these values during Docker login and image push operations.

Credentials are not hardcoded in the Jenkinsfile.

### Execution Environment

Jenkins runs locally on Windows using the Jenkins WAR file and Java 21.

The pipeline uses:

- Windows batch commands through Jenkins `bat` steps.
- Docker Desktop for building and pushing images.
- The Windows user's Kubernetes configuration for Minikube access.
- Helm and kubectl installed and accessible through the Windows environment.

Jenkins runs under the logged-in Windows user so it can access the same Docker Desktop environment and Kubernetes configuration used during manual testing.

The application files are maintained in a nested project directory inside the GitHub repository. The pipeline uses Jenkins' `dir()` step to execute Docker build and Helm commands from the project root, ensuring that relative paths resolve correctly.

### Implementation Status

The Jenkins CI/CD pipeline is implemented with the following stages:

| Stage | Status |
|---|---|
| GitHub checkout | Complete |
| Docker image build | Complete |
| Docker image verification | Complete |
| Docker Hub authentication and push | Complete |
| Helm chart lint | Complete |
| Helm deployment to Minikube | Complete |
| Kubernetes rollout verification | Complete |

### Future Enhancements

- Configure automatic pipeline execution on GitHub pushes.
- Improve Docker image versioning and tagging.
- Add automated application health checks.
- Extend the pipeline to deploy on Amazon EKS.
- Integrate infrastructure provisioning using Terraform.