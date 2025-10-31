# Microsegmentation Platform

A comprehensive microsegmentation solution for multi-tenant SaaS environments using **Cilium**, **Kyverno**, and **SPIRE** on Kubernetes.

## Overview

This platform provides defense-in-depth security through a dual-layer identity and policy enforcement system:

- **Layer 1 (Network)**: Cilium eBPF for high-performance L3-L7 network policy enforcement
- **Layer 2 (Application)**: SPIRE for cryptographic workload identity and mTLS

## Features

- ✅ **Zero-Trust Architecture**: Default-deny policies with identity-based access control
- ✅ **Multi-Tenant Isolation**: Complete logical isolation between tenant workloads
- ✅ **Automatic Policy Generation**: Kyverno auto-generates security policies for new tenants
- ✅ **Workload Identity**: SPIRE provides automatic mTLS and cryptographic identity
- ✅ **Real-time Observability**: Hubble integration for flow visibility and monitoring
- ✅ **Compliance Ready**: Built-in audit logging and compliance reporting

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     Control Plane                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Kyverno    │  │ SPIRE Server │  │    Hubble    │          │
│  │ Policy Engine│  │   Identity   │  │    Relay     │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Data Plane                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Tenant A Namespace                                       │   │
│  │  ┌──────┐  ┌──────┐  ┌──────┐                           │   │
│  │  │ Pod  │──│ Pod  │──│ Pod  │  + Cilium eBPF            │   │
│  │  │+SPIRE│  │+SPIRE│  │+SPIRE│  + SPIRE Agent (DaemonSet)│   │
│  │  └──────┘  └──────┘  └──────┘                           │   │
│  └──────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- Kubernetes 1.26+
- kubectl
- Helm 3.x
- Go 1.22+ (for development)
- [Task](https://taskfile.dev) (for running tasks)

### Installation

1. **Clone the repository**:
   ```bash
   git clone https://github.com/your-org/microseg.git
   cd microseg
   ```

2. **Install Task runner**:
   ```bash
   # macOS
   brew install go-task

   # Linux
   sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b /usr/local/bin
   ```

3. **Install platform dependencies** (Cilium, Kyverno, SPIRE):
   ```bash
   task k8s:install-deps
   ```

4. **Deploy the microsegmentation platform**:
   ```bash
   task k8s:deploy
   ```

5. **Deploy default policies**:
   ```bash
   task k8s:deploy-policies
   ```

6. **Check deployment status**:
   ```bash
   task k8s:status
   ```

## Development

### Setup Development Environment

```bash
# Install development tools
task setup

# Run tests
task test

# Run linters
task lint

# Build binaries
task build
```

### Run Locally

```bash
# Start API server in development mode (with hot reload)
task dev

# Or run directly
task dev:api
```

### Run Tests

```bash
# Unit tests
task test-unit

# Integration tests
task test-integration

# E2E tests
task test-e2e

# Coverage report
task test-coverage
```

## Usage

### Creating a Tenant

```bash
# Using the CLI
task build-cli
./bin/microseg-cli tenant create \
  --id=acme \
  --name="ACME Corporation" \
  --tier=premium

# Using the API
curl -X POST http://localhost:8080/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "tenant_id": "acme",
    "name": "ACME Corporation",
    "email": "admin@acme.com",
    "tier": "premium"
  }'
```

### Managing Policies

```bash
# List policies for a tenant
curl http://localhost:8080/api/v1/tenants/acme/policies \
  -H "Authorization: Bearer $TOKEN"

# Create a new policy
curl -X POST http://localhost:8080/api/v1/tenants/acme/policies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d @policy.json
```

### Viewing Network Flows

```bash
# Get flows for a tenant
curl http://localhost:8080/api/v1/tenants/acme/flows \
  -H "Authorization: Bearer $TOKEN"

# Get policy violations
curl http://localhost:8080/api/v1/tenants/acme/violations \
  -H "Authorization: Bearer $TOKEN"
```

## Task Commands

Common tasks available via `task`:

| Command | Description |
|---------|-------------|
| `task setup` | Setup development environment |
| `task build` | Build all binaries |
| `task test` | Run all tests |
| `task lint` | Run linters |
| `task k8s:install-deps` | Install Cilium, Kyverno, SPIRE |
| `task k8s:deploy` | Deploy microsegmentation platform |
| `task k8s:status` | Check deployment status |
| `task k8s:logs` | Show API server logs |
| `task docker:build` | Build Docker images |
| `task demo:setup` | Setup demo environment |

Run `task --list` to see all available tasks.

## Project Structure

```
.
├── cmd/
│   ├── api-server/         # API server entrypoint
│   └── cli/                # CLI tool
├── pkg/
│   ├── api/                # API server logic
│   ├── auth/               # Authentication service
│   ├── policy/             # Policy management
│   ├── tenant/             # Tenant management
│   ├── audit/              # Audit logging
│   └── observability/      # Observability service
├── internal/
│   ├── config/             # Configuration
│   ├── database/           # Database layer
│   ├── handlers/           # HTTP handlers
│   ├── middleware/         # HTTP middleware
│   └── models/             # Data models
├── manifests/
│   ├── cilium/             # Cilium configuration
│   ├── kyverno/            # Kyverno configuration
│   ├── spire/              # SPIRE configuration
│   └── policies/           # Default policies
├── deployments/
│   ├── docker/             # Dockerfiles
│   └── kubernetes/         # Kubernetes manifests
│       ├── base/           # Base manifests
│       └── overlays/       # Environment overlays
├── test/
│   ├── integration/        # Integration tests
│   └── e2e/                # End-to-end tests
├── docs/                   # Documentation
├── scripts/                # Utility scripts
└── Taskfile.yml            # Task definitions
```

## Documentation

- [High-Level Specification](SPEC.md)
- [Technical Design Document](TECHNICAL_DESIGN.md)
- [API Documentation](docs/api.md) (coming soon)
- [Operations Guide](docs/operations.md) (coming soon)

## Security

### Dual-Layer Defense

| Layer | Technology | Purpose | Performance |
|-------|------------|---------|-------------|
| Network | Cilium | Policy enforcement | <1µs per packet |
| Application | SPIRE | Cryptographic auth | ~1ms TLS handshake |

### Default Security Posture

- **Default Deny**: All traffic blocked unless explicitly allowed
- **Tenant Isolation**: Cross-tenant communication always denied
- **Identity Required**: All workloads must have valid SPIFFE identity
- **Audit Everything**: Complete audit trail of all API actions

## Performance

- Network policy enforcement: < 1 microsecond per packet (eBPF)
- Policy update propagation: < 30 seconds
- Support for 1000+ tenants per cluster
- Minimal overhead: < 5% latency impact

## Compliance

The platform supports compliance with:

- **SOC 2**: Logical access controls, audit logging
- **HIPAA**: Access controls, encryption, audit trails
- **PCI-DSS**: Network segmentation, access control
- **GDPR**: Data isolation, audit logs, right to deletion

## Contributing

Contributions are welcome! Please read our [Contributing Guidelines](CONTRIBUTING.md) before submitting PRs.

## License

[Apache 2.0](LICENSE)

## Support

- GitHub Issues: https://github.com/your-org/microseg/issues
- Documentation: https://docs.microseg.io
- Slack: #microseg

---

**Built with** ❤️ **using Cilium, Kyverno, and SPIRE**
