# Quickstart Guide

Get your microsegmentation platform up and running in 15 minutes.

## Prerequisites

- Kubernetes cluster (1.26+) with at least 3 nodes
- `kubectl` configured to access your cluster
- Helm 3.x installed
- Task installed (`brew install go-task` or see https://taskfile.dev)

## Installation Steps

### 1. Install Task Runner

```bash
# macOS
brew install go-task

# Linux
sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b ~/.local/bin
```

### 2. Install Platform Dependencies

```bash
# Install Cilium CNI
task k8s:install-cilium

# Install Kyverno Policy Engine
task k8s:install-kyverno

# Install SPIRE for workload identity
task k8s:install-spire

# Install cert-manager
task k8s:install-cert-manager
```

Wait for all components to be ready:

```bash
task k8s:status
```

### 3. Deploy Microsegmentation Platform

```bash
# Deploy the API server and control plane
task k8s:deploy

# Deploy default policies
task k8s:deploy-policies
```

### 4. Verify Installation

```bash
# Check all pods are running
kubectl get pods -n microseg-system
kubectl get pods -n kube-system -l app.kubernetes.io/name=cilium
kubectl get pods -n kyverno
kubectl get pods -n spire-system

# Check Cilium status
cilium status

# View API logs
task k8s:logs
```

### 5. Create Your First Tenant

```bash
# Build the CLI
task build-cli

# Create a tenant
./bin/microseg-cli tenant create \
  --id=demo \
  --name="Demo Tenant" \
  --email=admin@demo.com \
  --tier=standard
```

Verify the tenant was created:

```bash
# Check namespace
kubectl get namespace tenant-demo

# Check auto-generated policies
kubectl get ciliumnetworkpolicies -n tenant-demo

# Check SPIRE registration
kubectl get clusterspiffeids
```

### 6. Deploy a Sample Application

```bash
# Create a simple app in the tenant namespace
kubectl apply -f - <<EOF
apiVersion: v1
kind: ServiceAccount
metadata:
  name: nginx
  namespace: tenant-demo
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  namespace: tenant-demo
spec:
  replicas: 2
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
        tenant: demo
    spec:
      serviceAccountName: nginx
      containers:
      - name: nginx
        image: nginx:alpine
        ports:
        - containerPort: 80
---
apiVersion: v1
kind: Service
metadata:
  name: nginx
  namespace: tenant-demo
spec:
  selector:
    app: nginx
  ports:
  - port: 80
    targetPort: 80
EOF
```

### 7. Verify Security

```bash
# Check that the pod has tenant labels (auto-injected by Kyverno)
kubectl get pod -n tenant-demo -l app=nginx -o jsonpath='{.items[0].metadata.labels}'

# Verify SPIRE identity was assigned
kubectl exec -n tenant-demo deploy/nginx -- ls /run/spire/sockets/

# Try to access a pod in a different tenant (should fail)
# Create another tenant first
./bin/microseg-cli tenant create --id=other --name="Other Tenant" --tier=standard

# Deploy a pod in the other tenant
kubectl run test -n tenant-other --image=curlimages/curl --rm -it -- sh
# Try to curl nginx.tenant-demo (should timeout due to network policy)
```

### 8. View Observability Data

```bash
# Port-forward to Hubble UI
kubectl port-forward -n kube-system svc/hubble-ui 8081:80

# Open browser to http://localhost:8081
# Select namespace: tenant-demo
# See real-time network flows
```

### 9. Access the API

```bash
# Port-forward to the API server
kubectl port-forward -n microseg-system svc/microseg-api 8080:80

# Test the health endpoint
curl http://localhost:8080/health

# List tenants (requires authentication - TODO)
curl http://localhost:8080/api/v1/tenants
```

## Next Steps

### Development

If you want to develop the platform:

```bash
# Setup development environment
task setup

# Run tests
task test

# Run locally with hot reload
task dev
```

### Production Deployment

For production, use the production overlay:

```bash
kubectl apply -k deployments/kubernetes/overlays/prod
```

### CI/CD

See `.github/workflows/` for GitHub Actions examples (coming soon).

## Troubleshooting

### Cilium not starting

```bash
# Check kernel version (needs 4.19+)
uname -r

# Check eBPF support
cilium status --wait

# View logs
kubectl logs -n kube-system -l app.kubernetes.io/name=cilium
```

### SPIRE agent not connecting

```bash
# Check SPIRE server is running
kubectl get pods -n spire-system

# Check SPIRE agent logs
kubectl logs -n spire-system -l app=spire-agent

# Verify socket is mounted
kubectl exec -n tenant-demo deploy/nginx -- ls -la /run/spire/sockets/
```

### Policies not being generated

```bash
# Check Kyverno is running
kubectl get pods -n kyverno

# Check policy reports
kubectl get policyreport -A

# View Kyverno logs
kubectl logs -n kyverno -l app.kubernetes.io/name=kyverno
```

## Cleanup

To remove everything:

```bash
# Delete microsegmentation platform
task k8s:delete

# Delete tenants
kubectl delete namespace tenant-demo tenant-other

# Uninstall platform dependencies (optional)
helm uninstall cilium -n kube-system
helm uninstall kyverno -n kyverno
helm uninstall spire -n spire-system
helm uninstall cert-manager -n cert-manager
```

## Learn More

- [Full Documentation](README.md)
- [Architecture Spec](SPEC.md)
- [Technical Design](TECHNICAL_DESIGN.md)
- [All Task Commands](Taskfile.yml)

Run `task --list` to see all available commands.
