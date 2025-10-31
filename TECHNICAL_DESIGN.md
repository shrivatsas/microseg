# Microsegmentation Technical Design Document

## Document Information
- **Version**: 1.0
- **Last Updated**: 2025-10-09
- **Status**: Draft
- **Target Stack**: Cilium + Kyverno + SPIRE on Kubernetes

---

## Table of Contents
1. [Architecture Deep Dive](#1-architecture-deep-dive)
2. [Cilium Integration](#2-cilium-integration)
3. [Kyverno Policy Framework](#3-kyverno-policy-framework)
4. [Identity and Authentication](#4-identity-and-authentication)
5. [Tenant Isolation Implementation](#5-tenant-isolation-implementation)
6. [Data Plane Design](#6-data-plane-design)
7. [Control Plane Design](#7-control-plane-design)
8. [Policy Distribution](#8-policy-distribution)
9. [Observability Architecture](#9-observability-architecture)
10. [API Implementation](#10-api-implementation)
11. [Database Schema](#11-database-schema)
12. [Security Hardening](#12-security-hardening)
13. [Performance Optimization](#13-performance-optimization)
14. [Failure Scenarios](#14-failure-scenarios)

---

## 1. Architecture Deep Dive

### 1.1 System Context Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        External Systems                          │
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐      │
│  │   GitOps     │  │  Prometheus  │  │  External Auth   │      │
│  │ (ArgoCD/Flux)│  │   Grafana    │  │  (OIDC/SAML)     │      │
│  └──────┬───────┘  └──────┬───────┘  └────────┬─────────┘      │
└─────────┼──────────────────┼───────────────────┼─────────────────┘
          │                  │                   │
          ▼                  ▼                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                   Microsegmentation Platform                     │
│                                                                   │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                    Management API Layer                    │  │
│  │  ┌─────────┐  ┌──────────┐  ┌─────────┐  ┌──────────┐    │  │
│  │  │ Policy  │  │  Tenant  │  │  Audit  │  │   Flow   │    │  │
│  │  │   API   │  │   API    │  │   API   │  │   API    │    │  │
│  │  └─────────┘  └──────────┘  └─────────┘  └──────────┘    │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                    Control Plane                           │  │
│  │  ┌──────────────────────────────────────────────────────┐ │  │
│  │  │  Kyverno Policy Engine                               │ │  │
│  │  │  - Policy Validation    - Policy Generation          │ │  │
│  │  │  - Policy Mutation      - Background Scanning        │ │  │
│  │  └──────────────────────────────────────────────────────┘ │  │
│  │  ┌──────────────────────────────────────────────────────┐ │  │
│  │  │  SPIRE Server                                        │ │  │
│  │  │  - Workload Attestation - X.509-SVID Issuance       │ │  │
│  │  │  - JWT-SVID Generation  - CA Management             │ │  │
│  │  └──────────────────────────────────────────────────────┘ │  │
│  │  ┌──────────────────────────────────────────────────────┐ │  │
│  │  │  cert-manager                                        │ │  │
│  │  │  - Control Plane Certs  - Certificate Renewal        │ │  │
│  │  └──────────────────────────────────────────────────────┘ │  │
│  │  ┌──────────────────────────────────────────────────────┐ │  │
│  │  │  Hubble Relay                                        │ │  │
│  │  │  - Flow Aggregation     - Metrics Collection         │ │  │
│  │  │  - Service Map          - Policy Recommendations     │ │  │
│  │  └──────────────────────────────────────────────────────┘ │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                      Data Plane                            │  │
│  │  ┌─────────────────────────────────────────────────────┐  │  │
│  │  │  Node-Level Components (DaemonSets)                  │  │  │
│  │  │  ┌──────────────┐  ┌──────────────┐                 │  │  │
│  │  │  │Cilium Agent  │  │ SPIRE Agent  │                 │  │  │
│  │  │  │ eBPF Programs│  │  Workload    │                 │  │  │
│  │  │  │  - XDP       │  │  Attestation │                 │  │  │
│  │  │  │  - TC        │  │  - SVID      │                 │  │  │
│  │  │  │  - Socket    │  │  Injection   │                 │  │  │
│  │  │  └──────────────┘  └──────────────┘                 │  │  │
│  │  │  ┌──────────────┐  ┌──────────────┐                 │  │  │
│  │  │  │   Policy     │  │   Hubble     │                 │  │  │
│  │  │  │  Enforcement │  │   Observer   │                 │  │  │
│  │  │  └──────────────┘  └──────────────┘                 │  │  │
│  │  └─────────────────────────────────────────────────────┘  │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────────────────────────────────────────────┘
          │                  │                   │
          ▼                  ▼                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Tenant Workloads                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │  Tenant A    │  │  Tenant B    │  │  Tenant C    │          │
│  │  Namespace   │  │  Namespace   │  │  Namespace   │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└─────────────────────────────────────────────────────────────────┘
```

### 1.2 Component Interaction Flow

```
Tenant Onboarding Flow:
┌──────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│ User │────▶│ API     │────▶│ Kyverno │────▶│ K8s API │────▶│ Cilium  │
│      │     │ Server  │     │ Policy  │     │ Server  │     │ Agent   │
└──────┘     └─────────┘     └─────────┘     └─────────┘     └─────────┘
                │                 │               │               │
                │ 1. POST         │ 2. Generate   │ 3. Create     │ 4. Apply
                │ /tenants        │ Namespace     │ Resources     │ Network
                │                 │ + Policies    │               │ Policies
                │                 │               │               │
                │ 5. Response     │               │               │
                │◀────────────────────────────────────────────────┘

Traffic Flow (Pod A → Pod B):
┌──────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│Pod A │────▶│ eBPF    │────▶│ Policy  │────▶│ Pod B   │
│      │     │ XDP/TC  │     │ Check   │     │         │
└──────┘     └─────────┘     └─────────┘     └─────────┘
                │                 │
                │ 1. Intercept    │ 2. L3/L4/L7
                │ at kernel       │ Evaluation
                │                 │
                │ 3. Allow/Deny   │ 4. Log to
                │                 │ Hubble
                │                 │
                └─────────────────▼
                            ┌──────────┐
                            │  Hubble  │
                            │ Observer │
                            └──────────┘
```

---

## 2. Cilium Integration

### 2.1 Cilium CNI Configuration

```yaml
# cilium-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: cilium-config
  namespace: kube-system
data:
  # Enable eBPF-based masquerading
  enable-bpf-masquerade: "true"

  # Enable identity allocation for all pods
  enable-endpoint-health-checking: "true"
  enable-health-checking: "true"

  # Identity management
  identity-allocation-mode: "crd"
  identity-gc-interval: "15m0s"

  # Network policy enforcement
  enable-policy: "default"
  policy-enforcement-mode: "default"  # default deny

  # L7 policy support
  enable-l7-proxy: "true"

  # Hubble observability
  enable-hubble: "true"
  hubble-listen-address: ":4244"
  hubble-metrics-server: ":9091"
  hubble-metrics:
    - dns:query;ignoreAAAA
    - drop
    - tcp
    - flow
    - icmp
    - http

  # IPv4 settings
  enable-ipv4: "true"
  enable-ipv6: "false"

  # Tunnel mode (use native routing if possible)
  tunnel: "disabled"
  enable-auto-direct-routing: "true"

  # kube-proxy replacement (optional, for better performance)
  kube-proxy-replacement: "strict"

  # Encryption (optional, for data-in-transit encryption)
  enable-ipsec: "false"
  enable-wireguard: "true"
```

### 2.2 Cilium Network Policy Structure

#### 2.2.1 L3/L4 Network Policy

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-a-default-deny
  namespace: tenant-a
spec:
  description: "Default deny all traffic for tenant-a"
  endpointSelector: {}
  # Empty ingress/egress = deny all
  ingress: []
  egress: []
---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-a-allow-dns
  namespace: tenant-a
spec:
  description: "Allow DNS queries to kube-dns"
  endpointSelector:
    matchLabels:
      tenant: tenant-a
  egress:
    - toEndpoints:
        - matchLabels:
            k8s:io.kubernetes.pod.namespace: kube-system
            k8s-app: kube-dns
      toPorts:
        - ports:
            - port: "53"
              protocol: UDP
          rules:
            dns:
              - matchPattern: "*"
---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-a-internal-communication
  namespace: tenant-a
spec:
  description: "Allow internal pod-to-pod communication within tenant-a"
  endpointSelector:
    matchLabels:
      tenant: tenant-a
  ingress:
    - fromEndpoints:
        - matchLabels:
            tenant: tenant-a
            k8s:io.kubernetes.pod.namespace: tenant-a
  egress:
    - toEndpoints:
        - matchLabels:
            tenant: tenant-a
            k8s:io.kubernetes.pod.namespace: tenant-a
```

#### 2.2.2 L7 HTTP Policy

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-a-api-l7-policy
  namespace: tenant-a
spec:
  description: "L7 HTTP policy for API access"
  endpointSelector:
    matchLabels:
      app: api-gateway
      tenant: tenant-a
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: frontend
            tenant: tenant-a
      toPorts:
        - ports:
            - port: "8080"
              protocol: TCP
          rules:
            http:
              - method: "GET"
                path: "/api/v1/.*"
              - method: "POST"
                path: "/api/v1/.*"
                headers:
                  - "Content-Type: application/json"
              - method: "GET"
                path: "/health"
```

#### 2.2.3 Identity-Based Policy

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-cross-namespace-shared-service
  namespace: shared-services
spec:
  description: "Allow tenants to access shared logging service"
  endpointSelector:
    matchLabels:
      app: logging-service
  ingress:
    - fromEndpoints:
        - matchLabels:
            tenant: tenant-a
      toPorts:
        - ports:
            - port: "9200"
              protocol: TCP
    - fromEndpoints:
        - matchLabels:
            tenant: tenant-b
      toPorts:
        - ports:
            - port: "9200"
              protocol: TCP
```

### 2.3 Cilium ClusterWide Policies

```yaml
apiVersion: cilium.io/v2
kind: CiliumClusterwideNetworkPolicy
metadata:
  name: global-deny-cross-tenant
spec:
  description: "Deny all cross-tenant communication globally"
  endpointSelector: {}
  ingressDeny:
    - fromEndpoints:
        - matchExpressions:
            - key: tenant
              operator: Exists
      # Deny if source tenant != destination tenant
      # This is enforced by checking namespace labels
  egressDeny:
    - toEndpoints:
        - matchExpressions:
            - key: tenant
              operator: Exists
```

### 2.4 Cilium Identity Management

Cilium automatically assigns numeric security identities to pods based on their labels:

```
# Example identity mapping
ID      Labels
1       reserved:host
2       reserved:world
3       reserved:unmanaged
4       reserved:health
5       reserved:init
...
1000    k8s:app=frontend,k8s:tenant=tenant-a,k8s:io.kubernetes.pod.namespace=tenant-a
1001    k8s:app=api,k8s:tenant=tenant-a,k8s:io.kubernetes.pod.namespace=tenant-a
2000    k8s:app=frontend,k8s:tenant=tenant-b,k8s:io.kubernetes.pod.namespace=tenant-b
```

These identities are used in eBPF maps for fast policy lookups:
- No need for IP-based rules
- Dynamic identity assignment as pods scale
- Identity preserved across pod restarts

---

## 3. Kyverno Policy Framework

### 3.1 Kyverno Architecture

```
┌─────────────────────────────────────────────────────────┐
│              Kyverno Admission Controller                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  Webhook     │  │  Background  │  │   Policy     │  │
│  │  Handlers    │  │  Controller  │  │   Engine     │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
         │                    │                  │
         │                    │                  │
         ▼                    ▼                  ▼
┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│  Validation  │    │  Generation  │    │   Mutation   │
│  Policies    │    │  Policies    │    │   Policies   │
└──────────────┘    └──────────────┘    └──────────────┘
```

### 3.2 Tenant Namespace Generation Policy

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: generate-tenant-namespace-resources
  annotations:
    policies.kyverno.io/title: Generate Tenant Namespace Resources
    policies.kyverno.io/category: Multi-Tenancy
    policies.kyverno.io/subject: Namespace
spec:
  background: true
  rules:
    - name: generate-default-deny-netpol
      match:
        any:
          - resources:
              kinds:
                - Namespace
              selector:
                matchLabels:
                  microseg.io/tenant: "*"
      generate:
        apiVersion: cilium.io/v2
        kind: CiliumNetworkPolicy
        name: default-deny-all
        namespace: "{{request.object.metadata.name}}"
        synchronize: true
        data:
          spec:
            description: "Default deny all traffic"
            endpointSelector: {}
            ingress: []
            egress: []

    - name: generate-allow-dns
      match:
        any:
          - resources:
              kinds:
                - Namespace
              selector:
                matchLabels:
                  microseg.io/tenant: "*"
      generate:
        apiVersion: cilium.io/v2
        kind: CiliumNetworkPolicy
        name: allow-dns
        namespace: "{{request.object.metadata.name}}"
        synchronize: true
        data:
          spec:
            description: "Allow DNS queries"
            endpointSelector: {}
            egress:
              - toEndpoints:
                  - matchLabels:
                      k8s:io.kubernetes.pod.namespace: kube-system
                      k8s-app: kube-dns
                toPorts:
                  - ports:
                      - port: "53"
                        protocol: UDP

    - name: generate-resource-quota
      match:
        any:
          - resources:
              kinds:
                - Namespace
              selector:
                matchLabels:
                  microseg.io/tenant: "*"
      generate:
        apiVersion: v1
        kind: ResourceQuota
        name: tenant-quota
        namespace: "{{request.object.metadata.name}}"
        synchronize: true
        data:
          spec:
            hard:
              requests.cpu: "10"
              requests.memory: "20Gi"
              limits.cpu: "20"
              limits.memory: "40Gi"
              persistentvolumeclaims: "10"
              services.loadbalancers: "2"

    - name: generate-limit-range
      match:
        any:
          - resources:
              kinds:
                - Namespace
              selector:
                matchLabels:
                  microseg.io/tenant: "*"
      generate:
        apiVersion: v1
        kind: LimitRange
        name: tenant-limits
        namespace: "{{request.object.metadata.name}}"
        synchronize: true
        data:
          spec:
            limits:
              - default:
                  cpu: "500m"
                  memory: "512Mi"
                defaultRequest:
                  cpu: "100m"
                  memory: "128Mi"
                type: Container
```

### 3.3 Tenant Isolation Validation Policies

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: enforce-tenant-isolation
  annotations:
    policies.kyverno.io/title: Enforce Tenant Isolation
    policies.kyverno.io/category: Multi-Tenancy, Security
spec:
  validationFailureAction: Enforce
  background: false
  rules:
    - name: deny-cross-tenant-network-policy
      match:
        any:
          - resources:
              kinds:
                - CiliumNetworkPolicy
      validate:
        message: "Network policies cannot target resources in other tenant namespaces"
        deny:
          conditions:
            any:
              # Deny if policy tries to select endpoints from different tenant
              - key: "{{request.object.spec.ingress[].fromEndpoints[].matchLabels.tenant || ''}}"
                operator: NotEquals
                value: "{{request.namespace.labels.\"microseg.io/tenant\" || ''}}"
              - key: "{{request.object.spec.egress[].toEndpoints[].matchLabels.tenant || ''}}"
                operator: NotEquals
                value: "{{request.namespace.labels.\"microseg.io/tenant\" || ''}}"

    - name: require-tenant-label
      match:
        any:
          - resources:
              kinds:
                - Pod
                - Deployment
                - StatefulSet
                - DaemonSet
              namespaceSelector:
                matchExpressions:
                  - key: microseg.io/tenant
                    operator: Exists
      validate:
        message: "All workloads must have a tenant label matching the namespace"
        pattern:
          metadata:
            labels:
              tenant: "{{request.namespace.labels.\"microseg.io/tenant\"}}"

    - name: deny-host-namespace
      match:
        any:
          - resources:
              kinds:
                - Pod
              namespaceSelector:
                matchExpressions:
                  - key: microseg.io/tenant
                    operator: Exists
      validate:
        message: "Tenant pods cannot use host namespaces (network, PID, IPC)"
        pattern:
          spec:
            =(hostNetwork): false
            =(hostPID): false
            =(hostIPC): false

    - name: deny-privileged-containers
      match:
        any:
          - resources:
              kinds:
                - Pod
              namespaceSelector:
                matchExpressions:
                  - key: microseg.io/tenant
                    operator: Exists
      validate:
        message: "Tenant pods cannot run privileged containers"
        pattern:
          spec:
            containers:
              - =(securityContext):
                  =(privileged): false
                  =(allowPrivilegeEscalation): false
```

### 3.4 Policy Mutation for Tenant Context

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: inject-tenant-context
  annotations:
    policies.kyverno.io/title: Inject Tenant Context
spec:
  background: false
  rules:
    - name: add-tenant-labels
      match:
        any:
          - resources:
              kinds:
                - Pod
              namespaceSelector:
                matchExpressions:
                  - key: microseg.io/tenant
                    operator: Exists
      mutate:
        patchStrategicMerge:
          metadata:
            labels:
              +(tenant): "{{request.namespace.labels.\"microseg.io/tenant\"}}"
              +(microseg.io/managed): "true"
          spec:
            containers:
              - (name): "*"
                env:
                  - name: TENANT_ID
                    value: "{{request.namespace.labels.\"microseg.io/tenant\"}}"
                  - name: TENANT_NAMESPACE
                    value: "{{request.namespace}}"
```

---

## 4. Identity and Authentication

### 4.1 Dual-Layer Identity Architecture

The system uses a two-layer identity approach:

**Layer 1: Cilium Identity (Network Layer)**
- Numeric security identities based on Kubernetes labels
- Used for fast eBPF policy lookups in kernel space
- No cryptographic proof, label-based trust model
- Automatically assigned and managed by Cilium

**Layer 2: SPIRE Identity (Application Layer)**
- Cryptographic SPIFFE identities (X.509-SVID)
- Used for service-to-service mTLS authentication
- Automatic workload attestation and certificate rotation
- Provides cryptographic proof of identity

### 4.2 SPIRE Server Configuration

```yaml
# SPIRE Server Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: spire-server
  namespace: spire-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: spire-server
  template:
    metadata:
      labels:
        app: spire-server
    spec:
      serviceAccountName: spire-server
      containers:
        - name: spire-server
          image: ghcr.io/spiffe/spire-server:1.8.0
          args:
            - -config
            - /run/spire/config/server.conf
          ports:
            - containerPort: 8081
              name: grpc
          volumeMounts:
            - name: spire-config
              mountPath: /run/spire/config
            - name: spire-data
              mountPath: /run/spire/data
          livenessProbe:
            httpGet:
              path: /live
              port: 8080
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
      volumes:
        - name: spire-config
          configMap:
            name: spire-server-config
        - name: spire-data
          persistentVolumeClaim:
            claimName: spire-server-data

---
# SPIRE Server Configuration
apiVersion: v1
kind: ConfigMap
metadata:
  name: spire-server-config
  namespace: spire-system
data:
  server.conf: |
    server {
      bind_address = "0.0.0.0"
      bind_port = "8081"
      trust_domain = "microseg.local"
      data_dir = "/run/spire/data"
      log_level = "INFO"

      ca_subject = {
        country = ["US"]
        organization = ["Microsegmentation Platform"]
        common_name = "SPIRE CA"
      }

      ca_ttl = "87600h"  # 10 years
      default_x509_svid_ttl = "1h"
      default_jwt_svid_ttl = "5m"
    }

    plugins {
      DataStore "sql" {
        plugin_data {
          database_type = "postgres"
          connection_string = "postgresql://spire:password@postgres.spire-system.svc:5432/spire"
        }
      }

      KeyManager "memory" {
        plugin_data {}
      }

      NodeAttestor "k8s_psat" {
        plugin_data {
          clusters = {
            "microseg-cluster" = {
              service_account_allow_list = ["spire-system:spire-agent"]
            }
          }
        }
      }

      Notifier "k8sbundle" {
        plugin_data {
          namespace = "spire-system"
          config_map = "spire-bundle"
        }
      }
    }
```

### 4.3 SPIRE Agent Configuration

```yaml
# SPIRE Agent DaemonSet
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: spire-agent
  namespace: spire-system
spec:
  selector:
    matchLabels:
      app: spire-agent
  template:
    metadata:
      labels:
        app: spire-agent
    spec:
      hostPID: true
      hostNetwork: true
      dnsPolicy: ClusterFirstWithHostNet
      serviceAccountName: spire-agent
      initContainers:
        - name: init
          image: ghcr.io/spiffe/spire-agent:1.8.0
          command: ["/bin/sh"]
          args:
            - -c
            - |
              # Wait for SPIRE server
              until /opt/spire/bin/spire-agent healthcheck -socketPath /run/spire/sockets/agent.sock; do
                echo "Waiting for SPIRE agent socket..."
                sleep 2
              done
          volumeMounts:
            - name: spire-agent-socket
              mountPath: /run/spire/sockets
      containers:
        - name: spire-agent
          image: ghcr.io/spiffe/spire-agent:1.8.0
          args:
            - -config
            - /run/spire/config/agent.conf
          volumeMounts:
            - name: spire-config
              mountPath: /run/spire/config
            - name: spire-agent-socket
              mountPath: /run/spire/sockets
            - name: spire-bundle
              mountPath: /run/spire/bundle
          livenessProbe:
            exec:
              command:
                - /opt/spire/bin/spire-agent
                - healthcheck
                - -socketPath
                - /run/spire/sockets/agent.sock
          readinessProbe:
            exec:
              command:
                - /opt/spire/bin/spire-agent
                - healthcheck
                - -socketPath
                - /run/spire/sockets/agent.sock
                - --shallow
      volumes:
        - name: spire-config
          configMap:
            name: spire-agent-config
        - name: spire-agent-socket
          hostPath:
            path: /run/spire/sockets
            type: DirectoryOrCreate
        - name: spire-bundle
          configMap:
            name: spire-bundle

---
# SPIRE Agent Configuration
apiVersion: v1
kind: ConfigMap
metadata:
  name: spire-agent-config
  namespace: spire-system
data:
  agent.conf: |
    agent {
      data_dir = "/run/spire/data"
      log_level = "INFO"
      trust_domain = "microseg.local"
      server_address = "spire-server.spire-system.svc"
      server_port = "8081"
      socket_path = "/run/spire/sockets/agent.sock"
    }

    plugins {
      NodeAttestor "k8s_psat" {
        plugin_data {
          cluster = "microseg-cluster"
        }
      }

      KeyManager "memory" {
        plugin_data {}
      }

      WorkloadAttestor "k8s" {
        plugin_data {
          skip_kubelet_verification = true
        }
      }

      WorkloadAttestor "unix" {
        plugin_data {}
      }
    }
```

### 4.4 SPIRE Registration Entries

Registration entries define which workloads receive which SPIFFE IDs:

```yaml
# ClusterSPIFFEID CRD for automatic registration
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: tenant-workloads
spec:
  spiffeIDTemplate: "spiffe://microseg.local/ns/{{ .PodMeta.Namespace }}/sa/{{ .PodSpec.ServiceAccountName }}"
  podSelector:
    matchExpressions:
      - key: microseg.io/tenant
        operator: Exists
  workloadSelectorTemplates:
    - "k8s:ns:{{ .PodMeta.Namespace }}"
    - "k8s:sa:{{ .PodSpec.ServiceAccountName }}"
    - "k8s:pod-label:app:{{ index .PodMeta.Labels \"app\" }}"
    - "k8s:pod-label:tenant:{{ index .PodMeta.Labels \"tenant\" }}"
  federatesWith:
    - "spiffe://external-trust-domain.com"  # Optional federation
  dnsNameTemplates:
    - "{{ .PodMeta.Name }}.{{ .PodMeta.Namespace }}.svc.cluster.local"
  ttl: "1h"
```

### 4.5 Service Identity Structure (SPIFFE)

Each service gets a SPIFFE ID in the format:
```
spiffe://microseg.local/ns/<namespace>/sa/<service-account>
```

Examples:
```
spiffe://microseg.local/ns/tenant-a/sa/frontend
spiffe://microseg.local/ns/tenant-a/sa/api-service
spiffe://microseg.local/ns/tenant-b/sa/frontend
spiffe://microseg.local/ns/shared-services/sa/logging
```

### 4.6 Workload Identity Injection

SPIRE automatically injects X.509-SVIDs into workloads via the Unix Domain Socket:

```yaml
# Example pod with SPIRE identity injection
apiVersion: v1
kind: Pod
metadata:
  name: frontend
  namespace: tenant-a
  labels:
    app: frontend
    tenant: tenant-a
spec:
  serviceAccountName: frontend
  containers:
    - name: frontend
      image: acme/frontend:v1.0
      volumeMounts:
        - name: spire-agent-socket
          mountPath: /run/spire/sockets
          readOnly: true
      env:
        - name: SPIFFE_ENDPOINT_SOCKET
          value: "unix:///run/spire/sockets/agent.sock"
  volumes:
    - name: spire-agent-socket
      hostPath:
        path: /run/spire/sockets
        type: Directory
```

### 4.7 mTLS Configuration with SPIRE

Applications can use SPIRE for automatic mTLS:

```go
// Example: Go application using SPIRE for mTLS
package main

import (
    "context"
    "crypto/tls"
    "crypto/x509"
    "log"
    "net/http"

    "github.com/spiffe/go-spiffe/v2/spiffeid"
    "github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
    "github.com/spiffe/go-spiffe/v2/workloadapi"
)

func main() {
    ctx := context.Background()

    // Connect to SPIRE agent
    source, err := workloadapi.NewX509Source(ctx)
    if err != nil {
        log.Fatalf("Unable to create X509Source: %v", err)
    }
    defer source.Close()

    // Create TLS config that automatically rotates certificates
    tlsConfig := tlsconfig.MTLSServerConfig(source, source, tlsconfig.AuthorizeAny())

    // Create HTTPS server with mTLS
    server := &http.Server{
        Addr:      ":8443",
        TLSConfig: tlsConfig,
    }

    http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
        // Extract SPIFFE ID from client certificate
        if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
            spiffeID, err := spiffeid.FromString(r.TLS.PeerCertificates[0].URIs[0].String())
            if err == nil {
                log.Printf("Request from: %s", spiffeID.String())
            }
        }
        w.Write([]byte("Hello from mTLS secured API"))
    })

    log.Fatal(server.ListenAndServeTLS("", ""))
}
```

### 4.8 Certificate Management with cert-manager (Control Plane)

cert-manager is used for control plane components (not workloads):

```yaml
# Control Plane Certificate Issuer
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: control-plane-issuer
spec:
  ca:
    secretName: microseg-control-plane-ca

---
# Example: Hubble Relay TLS Certificate
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: hubble-relay-tls
  namespace: kube-system
spec:
  secretName: hubble-relay-tls
  duration: 2160h # 90 days
  renewBefore: 360h # 15 days
  issuerRef:
    name: control-plane-issuer
    kind: ClusterIssuer
  dnsNames:
    - hubble-relay.kube-system.svc
    - hubble-relay.kube-system.svc.cluster.local
  usages:
    - digital signature
    - key encipherment
    - server auth
    - client auth
```

### 4.9 Identity Verification Flow

```
Pod Startup → SPIRE Agent Attestation Flow:

1. Pod starts with serviceAccount
2. SPIRE Agent detects new workload (via Kubernetes Workload Attestor)
3. Agent attests workload identity:
   - Namespace: tenant-a
   - ServiceAccount: frontend
   - Pod labels: app=frontend, tenant=tenant-a
4. Agent requests SVID from SPIRE Server
5. Server checks registration entry
6. Server issues X.509-SVID: spiffe://microseg.local/ns/tenant-a/sa/frontend
7. Agent injects SVID via Unix socket at /run/spire/sockets/agent.sock
8. Application reads SVID and uses for mTLS

Certificate Rotation:
- X.509-SVID TTL: 1 hour
- Agent automatically rotates 50% before expiry
- Zero-downtime rotation (old cert valid during overlap)
```

---

## 5. Tenant Isolation Implementation

### 5.1 Tenant Namespace Template

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: tenant-${TENANT_ID}
  labels:
    microseg.io/tenant: "${TENANT_ID}"
    microseg.io/tier: "production"
    microseg.io/created-at: "${TIMESTAMP}"
    pod-security.kubernetes.io/enforce: "restricted"
    pod-security.kubernetes.io/audit: "restricted"
    pod-security.kubernetes.io/warn: "restricted"
  annotations:
    microseg.io/contact: "${TENANT_EMAIL}"
    microseg.io/quota-tier: "standard"
```

### 5.2 Tenant RBAC

```yaml
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: tenant-admin
  namespace: tenant-${TENANT_ID}

---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: tenant-admin-role
  namespace: tenant-${TENANT_ID}
rules:
  - apiGroups: ["", "apps", "batch"]
    resources: ["*"]
    verbs: ["*"]
  - apiGroups: ["cilium.io"]
    resources: ["ciliumnetworkpolicies"]
    verbs: ["get", "list", "watch"]
  # Cannot create/update/delete network policies (managed by platform)

---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: tenant-admin-binding
  namespace: tenant-${TENANT_ID}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: tenant-admin-role
subjects:
  - kind: ServiceAccount
    name: tenant-admin
    namespace: tenant-${TENANT_ID}
```

### 5.3 Tenant Onboarding Workflow

```go
// Pseudocode for tenant provisioning
type TenantProvisioningService struct {
    k8sClient kubernetes.Interface
    kyvernoClient kyvernoclient.Interface
}

func (s *TenantProvisioningService) ProvisionTenant(req TenantRequest) error {
    // 1. Validate tenant request
    if err := s.validateTenantRequest(req); err != nil {
        return err
    }

    // 2. Create namespace with tenant labels
    namespace := &corev1.Namespace{
        ObjectMeta: metav1.ObjectMeta{
            Name: fmt.Sprintf("tenant-%s", req.TenantID),
            Labels: map[string]string{
                "microseg.io/tenant": req.TenantID,
                "microseg.io/tier": req.Tier,
            },
        },
    }
    if _, err := s.k8sClient.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{}); err != nil {
        return err
    }

    // 3. Kyverno automatically generates:
    //    - Default-deny network policies
    //    - Allow DNS policy
    //    - Resource quotas
    //    - Limit ranges

    // Wait for policy generation
    time.Sleep(5 * time.Second)

    // 4. Create tenant-specific resources
    if err := s.createTenantServiceAccount(req.TenantID); err != nil {
        return err
    }

    // 5. Issue tenant certificate
    if err := s.issueTenantCertificate(req.TenantID); err != nil {
        return err
    }

    // 6. Create audit log stream
    if err := s.setupAuditLogging(req.TenantID); err != nil {
        return err
    }

    // 7. Record in database
    if err := s.db.CreateTenant(req); err != nil {
        return err
    }

    return nil
}
```

---

## 6. Data Plane Design

### 6.1 eBPF Program Flow

```
Packet Flow through Cilium eBPF:

   Incoming Packet
         │
         ▼
   ┌──────────┐
   │   XDP    │  (optional, for DDoS protection)
   └────┬─────┘
        │
        ▼
   ┌──────────┐
   │    TC    │  Traffic Control (ingress)
   └────┬─────┘
        │
        ▼
   ┌──────────────────────────┐
   │  Policy Lookup (eBPF Map)│
   │  - Source Identity       │
   │  - Dest Identity         │
   │  - L3/L4/L7 Rules        │
   └────┬─────────────────────┘
        │
        ├─────ALLOW────┐
        │              │
        ▼              ▼
    ┌───────┐    ┌─────────┐
    │ DROP  │    │ L7 Proxy│ (if L7 policy)
    └───┬───┘    └────┬────┘
        │             │
        │             ▼
        │        ┌──────────┐
        │        │ Envoy    │
        │        │ Filter   │
        │        └────┬─────┘
        │             │
        └─────────────┘
                 │
                 ▼
           ┌──────────┐
           │  Hubble  │ Log flow
           │ Observer │
           └────┬─────┘
                │
                ▼
          Destination Pod
```

### 6.2 eBPF Map Structures

```c
// Simplified eBPF map structures used by Cilium

// Identity to endpoint mapping
struct endpoint_info {
    __u32 ifindex;
    __u16 family;
    __u8 pad[2];
    union {
        struct {
            __be32 ip4;
        };
        struct {
            __be32 ip6[4];
        };
    };
    __u32 identity;
};

struct bpf_elf_map endpoints_map = {
    .type = BPF_MAP_TYPE_HASH,
    .size_key = sizeof(__u32),  // endpoint ID
    .size_value = sizeof(struct endpoint_info),
    .max_elem = 65536,
};

// Policy verdict map
struct policy_entry {
    __u32 action;  // ALLOW, DENY, REDIRECT
    __u32 port;
    __u32 nexthdr;
    __u32 auth_type;
};

struct bpf_elf_map policy_map = {
    .type = BPF_MAP_TYPE_HASH,
    .size_key = sizeof(struct policy_key),  // src_identity, dst_identity
    .size_value = sizeof(struct policy_entry),
    .max_elem = 1048576,
};
```

### 6.3 Connection Tracking

Cilium uses eBPF connection tracking for stateful firewalling:

```
Connection State Machine:

NEW ───▶ ESTABLISHED ───▶ CLOSING ───▶ CLOSED
  │                          ▲
  │                          │
  └──── (if denied) ─────────┘
```

Benefits:
- Return traffic automatically allowed for established connections
- No need for bidirectional rules
- Efficient state tracking in kernel

### 6.4 Cilium + SPIRE Integration

The dual-layer identity system works as follows:

```
Request Flow with Dual Identity:

┌─────────────┐                                 ┌─────────────┐
│  Frontend   │                                 │   API       │
│  Pod        │                                 │   Pod       │
│             │                                 │             │
│ Cilium ID:  │                                 │ Cilium ID:  │
│   1000      │                                 │   1001      │
│             │                                 │             │
│ SPIFFE ID:  │                                 │ SPIFFE ID:  │
│ tenant-a/   │                                 │ tenant-a/   │
│ sa/frontend │                                 │ sa/api      │
└─────┬───────┘                                 └─────▲───────┘
      │                                               │
      │ 1. HTTP Request                               │
      │    (no mTLS yet)                              │
      ▼                                               │
┌──────────────────────────────────────────────────────────┐
│         Cilium eBPF (Network Layer)                      │
│                                                           │
│  2. Extract Cilium IDs:                                  │
│     Source: 1000 (frontend, tenant-a)                    │
│     Dest: 1001 (api, tenant-a)                           │
│                                                           │
│  3. Lookup Policy (eBPF map):                            │
│     Key: {src:1000, dst:1001, port:8080}                 │
│     Result: ALLOW (same tenant)                          │
│                                                           │
│  4. L7 Policy Check:                                     │
│     HTTP method: POST                                    │
│     Path: /api/v1/users                                  │
│     Result: ALLOW                                        │
└────────────────────────┬─────────────────────────────────┘
                         │ 5. Packet forwarded
                         ▼
┌──────────────────────────────────────────────────────────┐
│         Application Layer (mTLS)                         │
│                                                           │
│  6. Frontend fetches X.509-SVID from SPIRE:              │
│     spiffe://microseg.local/ns/tenant-a/sa/frontend      │
│                                                           │
│  7. Establish mTLS with API pod                          │
│                                                           │
│  8. API pod verifies client cert:                        │
│     - Valid signature from SPIRE CA                      │
│     - SPIFFE ID matches expected tenant                  │
│     - Not expired (TTL: 1h)                              │
│                                                           │
│  9. Application-level authorization:                     │
│     - Extract tenant ID from SPIFFE ID                   │
│     - Verify request scope matches tenant                │
└──────────────────────────────────────────────────────────┘
```

**Why Both Layers?**

| Layer | Purpose | Performance | Use Case |
|-------|---------|-------------|----------|
| Cilium Identity | Network policy enforcement | <1µs per packet | Prevent unauthorized network access |
| SPIRE Identity | Cryptographic authentication | ~1ms TLS handshake | Verify caller identity, zero-trust |

**Example: Cross-Tenant Attack Prevention**

```
Scenario: Compromised pod in tenant-b tries to access tenant-a API

┌─────────────┐                                 ┌─────────────┐
│  Malicious  │                                 │   API       │
│  Pod        │                                 │   (tenant-a)│
│ (tenant-b)  │                                 │             │
│ Cilium ID:  │                                 │ Cilium ID:  │
│   2000      │                                 │   1001      │
└─────┬───────┘                                 └─────▲───────┘
      │                                               │
      │ 1. Attempt HTTP Request                       │
      ▼                                               │
┌──────────────────────────────────────────────────────────┐
│         Cilium eBPF (Layer 1 Defense)                    │
│                                                           │
│  2. Extract Cilium IDs:                                  │
│     Source: 2000 (tenant-b)                              │
│     Dest: 1001 (tenant-a)                                │
│                                                           │
│  3. Lookup Policy:                                       │
│     Key: {src:2000, dst:1001}                            │
│     Result: DENY (cross-tenant)                          │
│                                                           │
│  4. DROP packet + Log violation                          │
│     Reason: Cross-tenant communication not allowed       │
└──────────────────────────────────────────────────────────┘
         │
         ▼
   Request DROPPED
   (Never reaches application layer)

Even if attacker bypasses Cilium (unlikely):

┌──────────────────────────────────────────────────────────┐
│         SPIRE mTLS (Layer 2 Defense)                     │
│                                                           │
│  Attacker presents SPIFFE ID:                            │
│  spiffe://microseg.local/ns/tenant-b/sa/malicious        │
│                                                           │
│  API pod authorization check:                            │
│  - Extract tenant from SPIFFE ID: "tenant-b"             │
│  - Expected tenant: "tenant-a"                           │
│  - Result: 403 Forbidden                                 │
└──────────────────────────────────────────────────────────┘
```

**Configuration Example: Both Layers**

```yaml
# Layer 1: Cilium Network Policy
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: tenant-a-api-access
  namespace: tenant-a
spec:
  endpointSelector:
    matchLabels:
      app: api-service
  ingress:
    - fromEndpoints:
        - matchLabels:
            tenant: tenant-a  # Cilium identity check
      toPorts:
        - ports:
            - port: "8443"
              protocol: TCP
          rules:
            http:
              - method: "POST"
                path: "/api/.*"

---
# Layer 2: SPIRE Registration (automatic)
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: tenant-a-api
spec:
  spiffeIDTemplate: "spiffe://microseg.local/ns/tenant-a/sa/{{ .PodSpec.ServiceAccountName }}"
  podSelector:
    matchLabels:
      app: api-service
      tenant: tenant-a
  ttl: "1h"

---
# Application code authorization (pseudo-code)
func authorizeRequest(r *http.Request) error {
    // Extract SPIFFE ID from mTLS client cert
    spiffeID := extractSPIFFEID(r.TLS.PeerCertificates[0])

    // Parse tenant from SPIFFE ID
    // spiffe://microseg.local/ns/tenant-a/sa/frontend -> "tenant-a"
    clientTenant := parseTenant(spiffeID)

    // Get expected tenant from request context
    expectedTenant := r.Header.Get("X-Tenant-ID")

    if clientTenant != expectedTenant {
        return errors.New("tenant mismatch")
    }

    return nil
}
```

---

## 7. Control Plane Design

### 7.1 Management API Server

```go
// API Server Architecture

type APIServer struct {
    router *mux.Router
    db *Database
    k8sClient kubernetes.Interface
    authMiddleware *AuthMiddleware
}

// Key API endpoints
func (s *APIServer) RegisterRoutes() {
    // Tenant Management
    s.router.HandleFunc("/api/v1/tenants", s.CreateTenant).Methods("POST")
    s.router.HandleFunc("/api/v1/tenants", s.ListTenants).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}", s.GetTenant).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}", s.UpdateTenant).Methods("PUT")
    s.router.HandleFunc("/api/v1/tenants/{id}", s.DeleteTenant).Methods("DELETE")

    // Policy Management
    s.router.HandleFunc("/api/v1/tenants/{id}/policies", s.CreatePolicy).Methods("POST")
    s.router.HandleFunc("/api/v1/tenants/{id}/policies", s.ListPolicies).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}/policies/{policy_id}", s.GetPolicy).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}/policies/{policy_id}", s.UpdatePolicy).Methods("PUT")
    s.router.HandleFunc("/api/v1/tenants/{id}/policies/{policy_id}", s.DeletePolicy).Methods("DELETE")
    s.router.HandleFunc("/api/v1/policies/validate", s.ValidatePolicy).Methods("POST")

    // Observability
    s.router.HandleFunc("/api/v1/tenants/{id}/flows", s.GetFlows).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}/violations", s.GetViolations).Methods("GET")
    s.router.HandleFunc("/api/v1/tenants/{id}/topology", s.GetTopology).Methods("GET")

    // Audit
    s.router.HandleFunc("/api/v1/tenants/{id}/audit-logs", s.GetAuditLogs).Methods("GET")
    s.router.HandleFunc("/api/v1/reports/compliance", s.GenerateComplianceReport).Methods("POST")
}
```

### 7.2 Policy Validation Service

```go
type PolicyValidator struct {
    k8sClient kubernetes.Interface
}

func (v *PolicyValidator) ValidatePolicy(policy *CiliumNetworkPolicy) ([]ValidationError, error) {
    errors := []ValidationError{}

    // 1. Syntax validation
    if err := v.validateSyntax(policy); err != nil {
        errors = append(errors, ValidationError{
            Type: "SYNTAX_ERROR",
            Message: err.Error(),
        })
    }

    // 2. Tenant boundary validation
    if err := v.validateTenantBoundary(policy); err != nil {
        errors = append(errors, ValidationError{
            Type: "TENANT_ISOLATION_VIOLATION",
            Message: err.Error(),
        })
    }

    // 3. Conflict detection
    conflicts := v.detectConflicts(policy)
    errors = append(errors, conflicts...)

    // 4. Security best practices
    warnings := v.checkBestPractices(policy)
    errors = append(errors, warnings...)

    return errors, nil
}

func (v *PolicyValidator) validateTenantBoundary(policy *CiliumNetworkPolicy) error {
    tenantLabel := policy.Namespace // Assuming namespace == tenant

    // Check ingress rules
    for _, ingress := range policy.Spec.Ingress {
        for _, from := range ingress.FromEndpoints {
            if fromTenant, ok := from.MatchLabels["tenant"]; ok {
                if fromTenant != tenantLabel && fromTenant != "shared-services" {
                    return fmt.Errorf("policy cannot allow traffic from different tenant: %s", fromTenant)
                }
            }
        }
    }

    // Check egress rules
    for _, egress := range policy.Spec.Egress {
        for _, to := range egress.ToEndpoints {
            if toTenant, ok := to.MatchLabels["tenant"]; ok {
                if toTenant != tenantLabel && toTenant != "shared-services" {
                    return fmt.Errorf("policy cannot allow traffic to different tenant: %s", toTenant)
                }
            }
        }
    }

    return nil
}
```

---

## 8. Policy Distribution

### 8.1 Policy Lifecycle

```
┌─────────────┐
│ Git Repo    │
│ (Policies)  │
└──────┬──────┘
       │
       │ GitOps (ArgoCD/Flux)
       ▼
┌─────────────┐
│ API Server  │
│ Validation  │
└──────┬──────┘
       │
       │ kubectl apply
       ▼
┌─────────────┐
│ K8s API     │
│ Server      │
└──────┬──────┘
       │
       │ Admission Webhook
       ▼
┌─────────────┐
│  Kyverno    │
│  Validation │
└──────┬──────┘
       │
       │ If valid
       ▼
┌─────────────┐
│   etcd      │
│   Store     │
└──────┬──────┘
       │
       │ Watch
       ▼
┌─────────────┐
│ Cilium Agent│
│  (on nodes) │
└──────┬──────┘
       │
       │ Compile to eBPF
       ▼
┌─────────────┐
│ eBPF Maps   │
│  (kernel)   │
└─────────────┘
```

### 8.2 Policy Update Strategy

```go
type PolicyUpdateStrategy struct {
    updateMode string // "immediate", "canary", "scheduled"
}

func (s *PolicyUpdateStrategy) ApplyPolicy(policy *CiliumNetworkPolicy) error {
    switch s.updateMode {
    case "immediate":
        return s.applyImmediate(policy)
    case "canary":
        return s.applyCanary(policy)
    case "scheduled":
        return s.applyScheduled(policy)
    default:
        return fmt.Errorf("unknown update mode: %s", s.updateMode)
    }
}

func (s *PolicyUpdateStrategy) applyCanary(policy *CiliumNetworkPolicy) error {
    // 1. Apply to 10% of pods first
    canarySelector := policy.DeepCopy()
    canarySelector.Spec.EndpointSelector.MatchLabels["canary"] = "true"

    if err := s.k8sClient.Apply(canarySelector); err != nil {
        return err
    }

    // 2. Monitor for violations for 5 minutes
    time.Sleep(5 * time.Minute)
    violations, err := s.checkViolations(canarySelector)
    if err != nil || len(violations) > 0 {
        s.k8sClient.Delete(canarySelector)
        return fmt.Errorf("canary deployment failed: %d violations", len(violations))
    }

    // 3. If successful, apply to all
    return s.k8sClient.Apply(policy)
}
```

---

## 9. Observability Architecture

### 9.1 Hubble Integration

```yaml
# Hubble Relay Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: hubble-relay
  namespace: kube-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: hubble-relay
  template:
    metadata:
      labels:
        app: hubble-relay
    spec:
      containers:
        - name: hubble-relay
          image: quay.io/cilium/hubble-relay:v1.14.0
          args:
            - serve
            - --listen-address=:4245
            - --dial-timeout=10s
            - --retry-timeout=5m
          ports:
            - containerPort: 4245
              name: grpc
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
            limits:
              cpu: 500m
              memory: 512Mi
```

### 9.2 Flow Logging and Analysis

```go
type FlowCollector struct {
    hubbleClient observer.ObserverClient
    db *FlowDatabase
}

func (c *FlowCollector) CollectFlows(ctx context.Context, tenantID string) error {
    // Subscribe to Hubble flows
    req := &observer.GetFlowsRequest{
        Whitelist: []*flow.FlowFilter{
            {
                SourceLabel: []string{fmt.Sprintf("tenant=%s", tenantID)},
            },
            {
                DestinationLabel: []string{fmt.Sprintf("tenant=%s", tenantID)},
            },
        },
    }

    stream, err := c.hubbleClient.GetFlows(ctx, req)
    if err != nil {
        return err
    }

    // Process flows
    for {
        resp, err := stream.Recv()
        if err == io.EOF {
            break
        }
        if err != nil {
            return err
        }

        flow := resp.GetFlow()

        // Store in database
        c.db.InsertFlow(&FlowRecord{
            TenantID: tenantID,
            Timestamp: flow.Time.AsTime(),
            SourcePod: flow.Source.PodName,
            SourceNamespace: flow.Source.Namespace,
            DestPod: flow.Destination.PodName,
            DestNamespace: flow.Destination.Namespace,
            Protocol: flow.L4.GetTCP() != nil && "TCP" || "UDP",
            Port: getPort(flow),
            Verdict: flow.Verdict.String(),
            BytesSent: flow.TrafficDirection,
        })

        // Check for violations
        if flow.Verdict == flow.Verdict_DROPPED {
            c.handleViolation(tenantID, flow)
        }
    }

    return nil
}
```

### 9.3 Metrics Export

```yaml
# Prometheus ServiceMonitor for Hubble
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: hubble-metrics
  namespace: kube-system
spec:
  selector:
    matchLabels:
      app: hubble
  endpoints:
    - port: hubble-metrics
      interval: 30s
      path: /metrics

---
# Example Prometheus queries for dashboards

# Policy drops by tenant
sum(rate(hubble_drop_total{tenant="tenant-a"}[5m])) by (reason)

# Top talkers by tenant
topk(10, sum(rate(hubble_flows_total{source_tenant="tenant-a"}[5m])) by (destination_pod))

# Cross-tenant violation attempts
sum(rate(hubble_drop_total{reason="Policy denied"}[5m]))
  by (source_tenant, destination_tenant)
  != bool
  sum(rate(hubble_drop_total{source_tenant=destination_tenant, reason="Policy denied"}[5m]))

# L7 HTTP latency by tenant and endpoint
histogram_quantile(0.99,
  sum(rate(hubble_http_request_duration_seconds_bucket{tenant="tenant-a"}[5m]))
  by (le, http_path)
)
```

---

## 10. API Implementation

### 10.1 API Request/Response Models

```go
// Tenant API Models

type TenantCreateRequest struct {
    TenantID    string            `json:"tenant_id" validate:"required,alphanum,min=3,max=32"`
    Name        string            `json:"name" validate:"required"`
    Email       string            `json:"email" validate:"required,email"`
    Tier        string            `json:"tier" validate:"required,oneof=free standard premium"`
    Metadata    map[string]string `json:"metadata,omitempty"`
}

type TenantResponse struct {
    TenantID      string            `json:"tenant_id"`
    Name          string            `json:"name"`
    Email         string            `json:"email"`
    Tier          string            `json:"tier"`
    Namespace     string            `json:"namespace"`
    Status        string            `json:"status"`
    CreatedAt     time.Time         `json:"created_at"`
    UpdatedAt     time.Time         `json:"updated_at"`
    ResourceQuota ResourceQuota     `json:"resource_quota"`
    Metadata      map[string]string `json:"metadata"`
}

// Policy API Models

type PolicyCreateRequest struct {
    Name        string                    `json:"name" validate:"required"`
    Description string                    `json:"description"`
    Type        string                    `json:"type" validate:"required,oneof=ingress egress"`
    Rules       []NetworkPolicyRule       `json:"rules" validate:"required,min=1"`
    Labels      map[string]string         `json:"labels,omitempty"`
}

type NetworkPolicyRule struct {
    FromEndpoints []EndpointSelector     `json:"from_endpoints,omitempty"`
    ToEndpoints   []EndpointSelector     `json:"to_endpoints,omitempty"`
    ToPorts       []PortRule             `json:"to_ports,omitempty"`
    L7Rules       *L7Rules               `json:"l7_rules,omitempty"`
}

type EndpointSelector struct {
    MatchLabels      map[string]string `json:"match_labels,omitempty"`
    MatchExpressions []LabelSelector   `json:"match_expressions,omitempty"`
}

type PortRule struct {
    Port     string   `json:"port"`
    Protocol string   `json:"protocol" validate:"oneof=TCP UDP SCTP"`
}

type L7Rules struct {
    HTTP []HTTPRule `json:"http,omitempty"`
}

type HTTPRule struct {
    Method  string            `json:"method,omitempty"`
    Path    string            `json:"path,omitempty"`
    Headers map[string]string `json:"headers,omitempty"`
}

type PolicyResponse struct {
    ID          string            `json:"id"`
    TenantID    string            `json:"tenant_id"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Type        string            `json:"type"`
    Rules       []NetworkPolicyRule `json:"rules"`
    Status      string            `json:"status"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}

// Flow API Models

type FlowQueryRequest struct {
    TenantID      string    `json:"tenant_id"`
    StartTime     time.Time `json:"start_time"`
    EndTime       time.Time `json:"end_time"`
    SourcePod     string    `json:"source_pod,omitempty"`
    DestPod       string    `json:"dest_pod,omitempty"`
    Verdict       string    `json:"verdict,omitempty" validate:"omitempty,oneof=ALLOWED DROPPED"`
    Limit         int       `json:"limit,omitempty" validate:"omitempty,min=1,max=1000"`
}

type FlowResponse struct {
    Flows      []Flow           `json:"flows"`
    TotalCount int              `json:"total_count"`
    Page       int              `json:"page"`
    PageSize   int              `json:"page_size"`
}

type Flow struct {
    Timestamp         time.Time `json:"timestamp"`
    SourcePod         string    `json:"source_pod"`
    SourceNamespace   string    `json:"source_namespace"`
    SourceIP          string    `json:"source_ip"`
    DestPod           string    `json:"dest_pod"`
    DestNamespace     string    `json:"dest_namespace"`
    DestIP            string    `json:"dest_ip"`
    Protocol          string    `json:"protocol"`
    Port              int       `json:"port"`
    Verdict           string    `json:"verdict"`
    DropReason        string    `json:"drop_reason,omitempty"`
    BytesSent         int64     `json:"bytes_sent"`
    BytesReceived     int64     `json:"bytes_received"`
    L7Protocol        string    `json:"l7_protocol,omitempty"`
    L7Details         *L7Details `json:"l7_details,omitempty"`
}

type L7Details struct {
    HTTPMethod string `json:"http_method,omitempty"`
    HTTPPath   string `json:"http_path,omitempty"`
    HTTPStatus int    `json:"http_status,omitempty"`
}
```

### 10.2 API Authentication and Authorization

```go
type AuthMiddleware struct {
    jwtSecret []byte
    rbacEngine *RBACEngine
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract JWT token from header
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Missing authorization header", http.StatusUnauthorized)
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        // Validate JWT
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return m.jwtSecret, nil
        })

        if err != nil || !token.Valid {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Extract claims
        claims := token.Claims.(jwt.MapClaims)
        userID := claims["user_id"].(string)
        tenantID := claims["tenant_id"].(string)
        role := claims["role"].(string)

        // Store in context
        ctx := context.WithValue(r.Context(), "user_id", userID)
        ctx = context.WithValue(ctx, "tenant_id", tenantID)
        ctx = context.WithValue(ctx, "role", role)

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func (m *AuthMiddleware) Authorize(requiredPermission string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            tenantID := r.Context().Value("tenant_id").(string)
            role := r.Context().Value("role").(string)

            // Check if user has permission
            if !m.rbacEngine.HasPermission(tenantID, role, requiredPermission) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

// RBAC Permission Model
type RBACEngine struct {
    permissions map[string]map[string][]string // tenant -> role -> permissions
}

func (e *RBACEngine) HasPermission(tenantID, role, permission string) bool {
    if tenantPerms, ok := e.permissions[tenantID]; ok {
        if rolePerms, ok := tenantPerms[role]; ok {
            for _, perm := range rolePerms {
                if perm == permission || perm == "*" {
                    return true
                }
            }
        }
    }
    return false
}

// Permission constants
const (
    PermTenantRead        = "tenant:read"
    PermTenantWrite       = "tenant:write"
    PermPolicyRead        = "policy:read"
    PermPolicyWrite       = "policy:write"
    PermFlowRead          = "flow:read"
    PermAuditRead         = "audit:read"
    PermAllPermissions    = "*"
)
```

---

## 11. Database Schema

### 11.1 PostgreSQL Schema

```sql
-- Tenants table
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    tier VARCHAR(32) NOT NULL,
    namespace VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX idx_tenants_tenant_id ON tenants(tenant_id);
CREATE INDEX idx_tenants_status ON tenants(status);

-- Policies table
CREATE TABLE policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL REFERENCES tenants(tenant_id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    policy_type VARCHAR(32) NOT NULL,
    spec JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    UNIQUE(tenant_id, name)
);

CREATE INDEX idx_policies_tenant_id ON policies(tenant_id);
CREATE INDEX idx_policies_status ON policies(status);

-- Flows table (partitioned by time)
CREATE TABLE flows (
    id BIGSERIAL,
    tenant_id VARCHAR(64) NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    source_pod VARCHAR(255),
    source_namespace VARCHAR(64),
    source_ip INET,
    source_identity INTEGER,
    dest_pod VARCHAR(255),
    dest_namespace VARCHAR(64),
    dest_ip INET,
    dest_identity INTEGER,
    protocol VARCHAR(16),
    port INTEGER,
    verdict VARCHAR(16),
    drop_reason VARCHAR(255),
    bytes_sent BIGINT,
    bytes_received BIGINT,
    l7_protocol VARCHAR(32),
    l7_details JSONB,
    PRIMARY KEY (id, timestamp)
) PARTITION BY RANGE (timestamp);

-- Create monthly partitions
CREATE TABLE flows_2025_01 PARTITION OF flows
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');

CREATE INDEX idx_flows_tenant_timestamp ON flows(tenant_id, timestamp DESC);
CREATE INDEX idx_flows_verdict ON flows(verdict) WHERE verdict = 'DROPPED';

-- Audit logs table
CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64),
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    user_id VARCHAR(255),
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64),
    resource_id VARCHAR(255),
    details JSONB,
    ip_address INET,
    user_agent TEXT
);

CREATE INDEX idx_audit_tenant_timestamp ON audit_logs(tenant_id, timestamp DESC);
CREATE INDEX idx_audit_action ON audit_logs(action);

-- Policy violations table
CREATE TABLE policy_violations (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    source_pod VARCHAR(255),
    source_namespace VARCHAR(64),
    dest_pod VARCHAR(255),
    dest_namespace VARCHAR(64),
    protocol VARCHAR(16),
    port INTEGER,
    policy_name VARCHAR(255),
    violation_type VARCHAR(64),
    severity VARCHAR(16),
    details JSONB,
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_by VARCHAR(255),
    acknowledged_at TIMESTAMP
);

CREATE INDEX idx_violations_tenant_timestamp ON policy_violations(tenant_id, timestamp DESC);
CREATE INDEX idx_violations_acknowledged ON policy_violations(acknowledged) WHERE NOT acknowledged;
```

### 11.2 Time-Series Database (Optional - TimescaleDB)

```sql
-- Convert flows table to hypertable for better time-series performance
SELECT create_hypertable('flows', 'timestamp',
    chunk_time_interval => INTERVAL '1 day',
    partitioning_column => 'tenant_id',
    number_partitions => 10
);

-- Continuous aggregate for flow statistics
CREATE MATERIALIZED VIEW flow_stats_hourly
WITH (timescaledb.continuous) AS
SELECT
    tenant_id,
    time_bucket('1 hour', timestamp) AS hour,
    source_namespace,
    dest_namespace,
    protocol,
    COUNT(*) AS flow_count,
    SUM(bytes_sent) AS total_bytes_sent,
    SUM(bytes_received) AS total_bytes_received,
    COUNT(*) FILTER (WHERE verdict = 'DROPPED') AS dropped_count
FROM flows
GROUP BY tenant_id, hour, source_namespace, dest_namespace, protocol;

-- Add retention policy (keep raw flows for 30 days)
SELECT add_retention_policy('flows', INTERVAL '30 days');

-- Keep aggregated stats for 1 year
SELECT add_retention_policy('flow_stats_hourly', INTERVAL '1 year');
```

---

## 12. Security Hardening

### 12.1 Control Plane Security

```yaml
# Pod Security Policy for control plane components
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: microseg-control-plane
spec:
  privileged: false
  allowPrivilegeEscalation: false
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
  hostNetwork: false
  hostIPC: false
  hostPID: false
  runAsUser:
    rule: 'MustRunAsNonRoot'
  seLinux:
    rule: 'RunAsAny'
  supplementalGroups:
    rule: 'RunAsAny'
  fsGroup:
    rule: 'RunAsAny'
  readOnlyRootFilesystem: true

---
# Network Policy for control plane
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: control-plane-isolation
  namespace: microseg-system
spec:
  endpointSelector:
    matchLabels:
      component: control-plane
  ingress:
    # Allow from API server only
    - fromEndpoints:
        - matchLabels:
            component: kube-apiserver
      toPorts:
        - ports:
            - port: "8443"
              protocol: TCP
  egress:
    # Allow to K8s API
    - toEndpoints:
        - matchLabels:
            component: kube-apiserver
      toPorts:
        - ports:
            - port: "6443"
              protocol: TCP
    # Allow DNS
    - toEndpoints:
        - matchLabels:
            k8s-app: kube-dns
      toPorts:
        - ports:
            - port: "53"
              protocol: UDP
```

### 12.2 Secrets Management

```yaml
# External Secrets Operator integration with Vault
apiVersion: external-secrets.io/v1beta1
kind: SecretStore
metadata:
  name: vault-backend
  namespace: microseg-system
spec:
  provider:
    vault:
      server: "https://vault.example.com"
      path: "secret"
      version: "v2"
      auth:
        kubernetes:
          mountPath: "kubernetes"
          role: "microseg-control-plane"
          serviceAccountRef:
            name: microseg-sa

---
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: api-secrets
  namespace: microseg-system
spec:
  refreshInterval: 15m
  secretStoreRef:
    name: vault-backend
    kind: SecretStore
  target:
    name: api-credentials
    creationPolicy: Owner
  data:
    - secretKey: database-password
      remoteRef:
        key: microseg/database
        property: password
    - secretKey: jwt-secret
      remoteRef:
        key: microseg/api
        property: jwt_secret
```

### 12.3 Audit Logging

```go
type AuditLogger struct {
    db *Database
}

func (a *AuditLogger) LogAction(ctx context.Context, action AuditAction) error {
    userID := ctx.Value("user_id").(string)
    tenantID := ctx.Value("tenant_id").(string)
    ipAddress := getClientIP(ctx)
    userAgent := getUserAgent(ctx)

    log := &AuditLog{
        TenantID:     tenantID,
        Timestamp:    time.Now(),
        UserID:       userID,
        Action:       action.Action,
        ResourceType: action.ResourceType,
        ResourceID:   action.ResourceID,
        Details:      action.Details,
        IPAddress:    ipAddress,
        UserAgent:    userAgent,
    }

    // Store in database
    if err := a.db.InsertAuditLog(log); err != nil {
        return err
    }

    // Send to SIEM (optional)
    if a.siemEnabled {
        a.sendToSIEM(log)
    }

    return nil
}

// Middleware to automatically log all API actions
func AuditMiddleware(logger *AuditLogger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Capture response
            rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

            next.ServeHTTP(rec, r)

            // Log the action
            action := AuditAction{
                Action:       r.Method + " " + r.URL.Path,
                ResourceType: extractResourceType(r.URL.Path),
                ResourceID:   extractResourceID(r.URL.Path),
                Details: map[string]interface{}{
                    "status_code": rec.statusCode,
                    "duration_ms": time.Since(start).Milliseconds(),
                    "query_params": r.URL.Query(),
                },
            }

            logger.LogAction(r.Context(), action)
        })
    }
}
```

---

## 13. Performance Optimization

### 13.1 eBPF Program Optimization

```c
// Optimized eBPF policy lookup with multi-level caching

// Fast path: Check if connection is already established
SEC("tc")
int cilium_fast_path(struct __sk_buff *skb) {
    struct connection_key key = {};
    extract_connection_key(skb, &key);

    // L1: Check connection tracking cache (hot path)
    struct ct_entry *ct = bpf_map_lookup_elem(&ct_map, &key);
    if (ct && ct->state == CT_ESTABLISHED) {
        // Fast path: allowed connection
        __sync_fetch_and_add(&ct->packets, 1);
        __sync_fetch_and_add(&ct->bytes, skb->len);
        return TC_ACT_OK;
    }

    // L2: Check identity-based policy cache
    struct policy_key pkey = {
        .src_identity = get_src_identity(skb),
        .dst_identity = get_dst_identity(skb),
    };

    struct policy_entry *policy = bpf_map_lookup_elem(&policy_cache, &pkey);
    if (policy) {
        if (policy->action == POLICY_ALLOW) {
            // Create CT entry for future fast path
            create_ct_entry(&key);
            return TC_ACT_OK;
        } else {
            record_drop(skb, DROP_POLICY);
            return TC_ACT_SHOT;
        }
    }

    // Slow path: Full policy evaluation (rare)
    return cilium_slow_path(skb);
}
```

### 13.2 Policy Evaluation Caching

```go
type PolicyCache struct {
    cache *lru.Cache
    mutex sync.RWMutex
}

type PolicyCacheKey struct {
    SourceIdentity int
    DestIdentity   int
    Port           int
    Protocol       string
}

type PolicyCacheEntry struct {
    Decision  PolicyDecision
    ExpiresAt time.Time
    PolicyID  string
}

func (c *PolicyCache) Evaluate(key PolicyCacheKey) (PolicyDecision, bool) {
    c.mutex.RLock()
    defer c.mutex.RUnlock()

    if entry, ok := c.cache.Get(key); ok {
        cacheEntry := entry.(*PolicyCacheEntry)
        if time.Now().Before(cacheEntry.ExpiresAt) {
            return cacheEntry.Decision, true
        }
    }

    return PolicyDecision{}, false
}

func (c *PolicyCache) Set(key PolicyCacheKey, decision PolicyDecision, ttl time.Duration) {
    c.mutex.Lock()
    defer c.mutex.Unlock()

    c.cache.Add(key, &PolicyCacheEntry{
        Decision:  decision,
        ExpiresAt: time.Now().Add(ttl),
        PolicyID:  decision.PolicyID,
    })
}
```

### 13.3 Database Query Optimization

```sql
-- Materialized view for tenant dashboards (refresh every 5 minutes)
CREATE MATERIALIZED VIEW tenant_dashboard_stats AS
SELECT
    tenant_id,
    COUNT(*) FILTER (WHERE timestamp > NOW() - INTERVAL '1 hour') AS flows_last_hour,
    COUNT(*) FILTER (WHERE verdict = 'DROPPED' AND timestamp > NOW() - INTERVAL '1 hour') AS drops_last_hour,
    COUNT(DISTINCT source_pod) AS active_source_pods,
    COUNT(DISTINCT dest_pod) AS active_dest_pods,
    pg_size_pretty(SUM(bytes_sent + bytes_received)) AS total_traffic,
    MAX(timestamp) AS last_activity
FROM flows
WHERE timestamp > NOW() - INTERVAL '24 hours'
GROUP BY tenant_id;

CREATE UNIQUE INDEX idx_tenant_dashboard_tenant ON tenant_dashboard_stats(tenant_id);

-- Refresh schedule
CREATE OR REPLACE FUNCTION refresh_dashboard_stats()
RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY tenant_dashboard_stats;
END;
$$ LANGUAGE plpgsql;

-- Cron job to refresh every 5 minutes
SELECT cron.schedule('refresh-dashboard', '*/5 * * * *', 'SELECT refresh_dashboard_stats()');
```

---

## 14. Failure Scenarios

### 14.1 Failure Modes and Recovery

| Component | Failure Mode | Impact | Recovery Strategy | RTO | RPO |
|-----------|-------------|--------|-------------------|-----|-----|
| Cilium Agent | Pod crash | Network policies not enforced on node | Auto-restart by kubelet, policies reloaded from etcd | < 30s | 0 |
| Cilium Agent | Node failure | All pods on node affected | Pods rescheduled to healthy nodes | < 2min | 0 |
| Kyverno | Admission webhook down | Cannot create/update resources | Webhook timeout allows operations, backup webhook replica | < 10s | 0 |
| cert-manager | CA cert expired | Cannot issue new certificates | Emergency CA rotation procedure, pre-issued backup certs | < 15min | 0 |
| Hubble Relay | Service unavailable | No observability data | Use local Hubble on each node, relay auto-restarts | < 1min | 5min |
| API Server | Database down | Cannot manage tenants/policies | Read-only mode using cache, database HA failover | < 30s | 0 |
| API Server | Pod crash | API unavailable | Multiple replicas behind load balancer | 0 | 0 |
| etcd | Quorum loss | Kubernetes control plane down | Multi-zone etcd cluster, automated backup/restore | < 5min | 5min |

### 14.2 Degraded Mode Operations

```go
type DegradedModeHandler struct {
    healthChecker *HealthChecker
    cache *PolicyCache
}

func (h *DegradedModeHandler) HandleRequest(req *PolicyRequest) (*PolicyResponse, error) {
    // Check component health
    health := h.healthChecker.GetHealth()

    if !health.Database.Healthy {
        // Database down: serve from cache
        if cachedPolicy, ok := h.cache.Get(req); ok {
            return cachedPolicy, nil
        }
        return nil, errors.New("service degraded: database unavailable")
    }

    if !health.Kyverno.Healthy {
        // Kyverno down: allow operations but skip validation
        log.Warn("Kyverno unavailable, skipping policy validation")
        return h.applyPolicyWithoutValidation(req)
    }

    // Normal operation
    return h.applyPolicy(req)
}
```

### 14.3 Split-Brain Prevention

```go
// Leader election for control plane components
type LeaderElection struct {
    k8sClient kubernetes.Interface
    lockName  string
    identity  string
}

func (le *LeaderElection) RunWithLeaderElection(ctx context.Context, run func(ctx context.Context)) error {
    lock := &resourcelock.LeaseLock{
        LeaseMeta: metav1.ObjectMeta{
            Name:      le.lockName,
            Namespace: "microseg-system",
        },
        Client: le.k8sClient.CoordinationV1(),
        LockConfig: resourcelock.ResourceLockConfig{
            Identity: le.identity,
        },
    }

    leaderelection.RunOrDie(ctx, leaderelection.LeaderElectionConfig{
        Lock:            lock,
        ReleaseOnCancel: true,
        LeaseDuration:   15 * time.Second,
        RenewDeadline:   10 * time.Second,
        RetryPeriod:     2 * time.Second,
        Callbacks: leaderelection.LeaderCallbacks{
            OnStartedLeading: func(ctx context.Context) {
                log.Info("Became leader, starting control plane operations")
                run(ctx)
            },
            OnStoppedLeading: func() {
                log.Info("Lost leadership, shutting down")
            },
        },
    })

    return nil
}
```

---

## 15. Deployment Architecture

### 15.1 Production Deployment Topology

```
┌─────────────────────────────────────────────────────────────┐
│                         Region: us-east-1                    │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              Availability Zone A                        │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │ │
│  │  │ Control Plane│  │    Worker    │  │    Worker    │ │ │
│  │  │  - Kyverno   │  │   Nodes      │  │   Nodes      │ │ │
│  │  │  - cert-mgr  │  │  - Cilium    │  │  - Cilium    │ │ │
│  │  │  - Hubble    │  │  - Tenants   │  │  - Tenants   │ │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘ │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              Availability Zone B                        │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │ │
│  │  │ Control Plane│  │    Worker    │  │    Worker    │ │ │
│  │  │  - Kyverno   │  │   Nodes      │  │   Nodes      │ │ │
│  │  │  - cert-mgr  │  │  - Cilium    │  │  - Cilium    │ │ │
│  │  │  - Hubble    │  │  - Tenants   │  │  - Tenants   │ │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘ │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              Availability Zone C                        │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │ │
│  │  │ Control Plane│  │    Worker    │  │    Worker    │ │ │
│  │  │  - Kyverno   │  │   Nodes      │  │   Nodes      │ │ │
│  │  │  - cert-mgr  │  │  - Cilium    │  │  - Cilium    │ │ │
│  │  │  - Hubble    │  │  - Tenants   │  │  - Tenants   │ │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘ │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐ │
│  │                   Shared Services                       │ │
│  │  - RDS PostgreSQL (Multi-AZ)                            │ │
│  │  - ElastiCache Redis (Cluster Mode)                     │ │
│  │  - S3 (Audit Logs, Backups)                             │ │
│  │  - ALB (API Gateway)                                    │ │
│  └────────────────────────────────────────────────────────┘ │
└───────────────────────────────────────────────────────────────┘
```

### 15.2 Resource Requirements

```yaml
# Control Plane Resources
---
Component: Kyverno
  Replicas: 3 (1 per AZ)
  CPU: 500m request, 2000m limit
  Memory: 512Mi request, 2Gi limit
  Storage: N/A

Component: cert-manager
  Replicas: 2
  CPU: 100m request, 500m limit
  Memory: 128Mi request, 512Mi limit
  Storage: N/A

Component: Hubble Relay
  Replicas: 3 (1 per AZ)
  CPU: 200m request, 1000m limit
  Memory: 256Mi request, 1Gi limit
  Storage: N/A

Component: API Server
  Replicas: 3 (1 per AZ)
  CPU: 1000m request, 4000m limit
  Memory: 1Gi request, 4Gi limit
  Storage: N/A

Component: SPIRE Server
  Replicas: 3 (1 per AZ)
  CPU: 200m request, 1000m limit
  Memory: 256Mi request, 1Gi limit
  Storage: 10Gi for registration entries and CA keys (persistent)

# Data Plane Resources (per node)
---
Component: Cilium Agent
  DaemonSet: 1 per node
  CPU: 500m request, 2000m limit
  Memory: 512Mi request, 2Gi limit (scales with # of endpoints)
  Storage: 10Gi for eBPF programs and logs

Component: SPIRE Agent
  DaemonSet: 1 per node
  CPU: 100m request, 500m limit
  Memory: 128Mi request, 512Mi limit
  Storage: 1Gi for cached SVIDs

Component: Hubble Observer
  DaemonSet: 1 per node (embedded in Cilium)
  CPU: 100m request, 500m limit
  Memory: 256Mi request, 1Gi limit
```

---

## Appendix A: Complete Example

### Tenant Onboarding Example

```yaml
# Step 1: API call to create tenant
POST /api/v1/tenants
{
  "tenant_id": "acme-corp",
  "name": "ACME Corporation",
  "email": "admin@acme.com",
  "tier": "premium"
}

# Step 2: Namespace automatically created by API
---
apiVersion: v1
kind: Namespace
metadata:
  name: tenant-acme-corp
  labels:
    microseg.io/tenant: acme-corp
    microseg.io/tier: premium

# Step 3: Kyverno generates default policies
---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: default-deny-all
  namespace: tenant-acme-corp
spec:
  description: "Default deny all traffic"
  endpointSelector: {}
  ingress: []
  egress: []

---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: allow-dns
  namespace: tenant-acme-corp
spec:
  endpointSelector: {}
  egress:
    - toEndpoints:
        - matchLabels:
            k8s:io.kubernetes.pod.namespace: kube-system
            k8s-app: kube-dns
      toPorts:
        - ports:
            - port: "53"
              protocol: UDP

# Step 4: SPIRE automatically creates registration entries
---
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: tenant-acme-corp-workloads
spec:
  spiffeIDTemplate: "spiffe://microseg.local/ns/tenant-acme-corp/sa/{{ .PodSpec.ServiceAccountName }}"
  podSelector:
    matchLabels:
      tenant: acme-corp
  workloadSelectorTemplates:
    - "k8s:ns:tenant-acme-corp"
    - "k8s:sa:{{ .PodSpec.ServiceAccountName }}"
  ttl: "1h"

# Step 5: Deploy tenant application
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: frontend
  namespace: tenant-acme-corp

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: frontend
  namespace: tenant-acme-corp
spec:
  replicas: 3
  selector:
    matchLabels:
      app: frontend
      tenant: acme-corp
  template:
    metadata:
      labels:
        app: frontend
        tenant: acme-corp
    spec:
      serviceAccountName: frontend
      containers:
        - name: frontend
          image: acme/frontend:v1.0
          ports:
            - containerPort: 8080
          volumeMounts:
            - name: spire-agent-socket
              mountPath: /run/spire/sockets
              readOnly: true
          env:
            - name: SPIFFE_ENDPOINT_SOCKET
              value: "unix:///run/spire/sockets/agent.sock"
      volumes:
        - name: spire-agent-socket
          hostPath:
            path: /run/spire/sockets
            type: Directory

# Step 6: Create L7 policy for frontend -> API
---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: frontend-to-api
  namespace: tenant-acme-corp
spec:
  endpointSelector:
    matchLabels:
      app: api
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: frontend
            tenant: acme-corp
      toPorts:
        - ports:
            - port: "8080"
              protocol: TCP
          rules:
            http:
              - method: "GET"
                path: "/api/.*"
              - method: "POST"
                path: "/api/.*"
```

---

**End of Technical Design Document**

This document provides the detailed technical specifications for implementing a microsegmentation solution using Cilium, Kyverno, and SPIRE on Kubernetes. The dual-layer identity approach (Cilium for network-level + SPIRE for application-level) provides defense-in-depth security for multi-tenant SaaS environments.

For implementation guidance, refer to the deployment runbooks and operational procedures.
