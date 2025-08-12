# Harbor Runtime Behavior Profile Scanner

This project extends Harbor's Pluggable Scanner API to support runtime behavior profiling by integrating Kubescape node-agent with Harbor for runtime anomaly detection.

## Overview

The Harbor Runtime Behavior Profile Scanner provides:
- **API Extension**: Extended Harbor Pluggable Scanner API specification for runtime behavior profiling
- **Golang Adapter**: Integration between Kubescape node-agent and Harbor
- **Runtime Profiling**: SPDX-compliant SBoM generation for runtime behavior analysis
- **UI Enhancements**: Harbor UI improvements for mismatch visualization and runtime profile management

## Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Harbor UI     │    │  Harbor Scanner  │    │ Kubescape Node  │
│                 │◄──►│     Adapter      │◄──►│     Agent      │
│                 │    │   (Golang)       │    │                 │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Harbor DB     │    │  Runtime Profile │    │  Node Metrics   │
│                 │    │   Repository     │    │                 │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

## Features

- **Runtime Behavior Profiling**: Continuous monitoring and profiling of container runtime behavior
- **Anomaly Detection**: Real-time detection of behavioral deviations from baseline profiles
- **SPDX Compliance**: Standardized SBoM format for runtime behavior profiles
- **Kubernetes Integration**: Native support for Kubernetes environments
- **Harbor Integration**: Seamless integration with existing Harbor infrastructure

## Project Structure

```
├── api/                    # API specifications and OpenAPI docs
├── cmd/                    # Main application entry points
├── internal/               # Internal packages and business logic
├── pkg/                    # Public packages for external use
├── deployments/            # Kubernetes manifests and deployment files
├── ui/                     # Harbor UI enhancements
├── docs/                   # Documentation and design docs
├── scripts/                # Build and deployment scripts
├── tests/                  # Test files and test data
├── go.mod                  # Go module file
├── go.sum                  # Go module checksums
├── Dockerfile              # Container image definition
├── Makefile                # Build and development commands
└── README.md               # This file
```

## Prerequisites

- Go 1.21+
- Docker 20.10+
- Kubernetes 1.25+
- Harbor 2.8+
- Kubescape 0.1+

## Quick Start

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd harbor-runtime-scanner
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Build the scanner**
   ```bash
   make build
   ```

4. **Deploy to Kubernetes**
   ```bash
   make deploy
   ```

5. **Configure Harbor**
   ```bash
   make configure-harbor
   ```

## Development

### Building
```bash
make build          # Build all binaries
make test           # Run tests
make lint           # Run linters
make docker-build   # Build Docker image
```

### Testing
```bash
make test-unit      # Run unit tests
make test-integration # Run integration tests
make test-e2e       # Run end-to-end tests
```

### Deployment
```bash
make deploy         # Deploy to Kubernetes
make undeploy       # Remove from Kubernetes
make upgrade        # Upgrade existing deployment
```

## API Documentation

The extended Harbor Pluggable Scanner API specification is available in the `api/` directory:

- [OpenAPI Specification](api/openapi.yaml)
- [Runtime Profile Schema](api/schemas/runtime-profile.yaml)
- [Scanner Adapter Interface](api/scanner-adapter.yaml)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions:
- Create an issue in the GitHub repository
- Check the [documentation](docs/)
- Review the [troubleshooting guide](docs/troubleshooting.md) 