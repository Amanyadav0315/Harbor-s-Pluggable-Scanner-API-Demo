# Harbor Integration Guide

This guide explains how to integrate the Harbor Runtime Behavior Profile Scanner with your Harbor instance to enable runtime behavior profiling and anomaly detection.

## Overview

The Harbor Runtime Behavior Profile Scanner extends Harbor's Pluggable Scanner API to provide:
- Runtime behavior profiling of container workloads
- Anomaly detection based on behavioral deviations
- SPDX-compliant SBoM generation for runtime profiles
- Integration with Kubescape for Kubernetes security insights

## Prerequisites

- Harbor 2.8+ installed and running
- Kubernetes cluster with Kubescape node-agent deployed
- PostgreSQL database for storing runtime profiles
- Access to Harbor's configuration

## Integration Steps

### 1. Deploy the Runtime Scanner

First, deploy the runtime scanner to your Kubernetes cluster:

```bash
# Clone the repository
git clone https://github.com/harbor-runtime-scanner
cd harbor-runtime-scanner

# Deploy to Kubernetes
make deploy
```

### 2. Configure Harbor Scanner Adapter

In your Harbor configuration, add the runtime scanner as a new scanner adapter:

```yaml
# harbor.yml
scanner:
  adapters:
    - name: runtime-behavior-scanner
      url: http://harbor-runtime-scanner-service:8080
      auth: none
      skip_cert_verify: false
      timeout: 300s
```

### 3. Register Scanner in Harbor UI

1. Log into Harbor UI as an administrator
2. Navigate to **Administration** → **Interrogation Services** → **Scanners**
3. Click **New Scanner**
4. Configure the scanner:
   - **Name**: Runtime Behavior Scanner
   - **Description**: Extended scanner for runtime behavior profiling
   - **Endpoint**: `http://harbor-runtime-scanner-service:8080`
   - **Auth**: None (or configure as needed)
   - **Skip certificate verification**: Based on your setup
   - **Timeout**: 300 seconds

### 4. Set Scanner as Default (Optional)

To make the runtime scanner the default for all projects:

1. Go to **Administration** → **Interrogation Services** → **Scanners**
2. Find the Runtime Behavior Scanner
3. Click **Set as Default**

## Configuration

### Environment Variables

The scanner can be configured using environment variables:

```bash
# Database configuration
DB_HOST=postgresql
DB_PORT=5432
DB_USERNAME=harbor_scanner
DB_PASSWORD=harbor_scanner_password
DB_NAME=harbor_scanner

# Kubescape configuration
KUBESCAPE_API_ENDPOINT=http://kubescape-service:8080
KUBESCAPE_TOKEN=your-token
KUBESCAPE_CLUSTER_ID=your-cluster-id

# Scanner configuration
SCANNER_ANOMALY_THRESHOLD=0.8
SCANNER_PROFILE_RETENTION_DAYS=90
```

### Configuration File

You can also use a configuration file:

```bash
# Copy sample configuration
cp config/config.yaml.sample config/config.yaml

# Edit configuration
vi config/config.yaml

# Run with configuration
./harbor-runtime-scanner -c config/config.yaml
```

## Usage

### Automatic Scanning

Once integrated, Harbor will automatically use the runtime scanner for:
- New image pushes
- Image updates
- Manual scan requests

### Manual Scanning

You can manually trigger scans through the Harbor UI:

1. Navigate to a project
2. Select an image
3. Click **Scan** → **Runtime Behavior Scanner**
4. View results in the **Vulnerabilities** tab

### API Usage

You can also use the scanner API directly:

```bash
# Health check
curl http://harbor-runtime-scanner-service:8080/health

# Get scanner metadata
curl http://harbor-runtime-scanner-service:8080/metadata

# List runtime profiles
curl http://harbor-runtime-scanner-service:8080/profiles

# Get specific profile
curl http://harbor-runtime-scanner-service:8080/profiles/{profileId}
```

## Runtime Behavior Profiles

### Profile Structure

Runtime behavior profiles are stored in SPDX-compliant format:

```json
{
  "id": "profile-uuid",
  "namespace": "default",
  "workload_name": "nginx-deployment",
  "workload_type": "deployment",
  "profile_data": {
    "spdx_version": "2.3",
    "document_name": "Runtime-Profile-nginx",
    "packages": [
      {
        "spdx_id": "SPDXRef-ProcessPatterns",
        "name": "Process Creation Patterns",
        "version_info": "1.0",
        "description": "Runtime process creation behavior patterns"
      }
    ]
  },
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Anomaly Detection

The scanner automatically detects behavioral anomalies:

- **Process Creation**: Unexpected process spawning
- **Network Connections**: Unusual network activity
- **File Access**: Suspicious file operations
- **System Calls**: Unauthorized system calls

## Monitoring and Metrics

### Health Checks

The scanner provides health check endpoints:

- `/health` - Overall health status
- `/metrics` - Prometheus metrics
- `/metadata` - Scanner information

### Metrics

Key metrics include:

- Total scans performed
- Active scans
- Runtime profiles created
- Anomalies detected
- Scan success/failure rates

### Prometheus Integration

Metrics are exposed in Prometheus format for integration with monitoring systems.

## Troubleshooting

### Common Issues

1. **Scanner not responding**
   - Check pod status: `kubectl get pods -n harbor-runtime-scanner`
   - Check logs: `kubectl logs -n harbor-runtime-scanner deployment/harbor-runtime-scanner`

2. **Database connection issues**
   - Verify PostgreSQL is running
   - Check database credentials in secrets
   - Ensure network connectivity

3. **Kubescape integration problems**
   - Verify Kubescape node-agent is deployed
   - Check API endpoint configuration
   - Validate authentication tokens

### Logs

Enable debug logging for troubleshooting:

```yaml
logging:
  level: "debug"
  format: "json"
  output: "stdout"
```

### Support

For additional support:
- Check the [GitHub repository](https://github.com/harbor-runtime-scanner)
- Review the [API documentation](api/openapi.yaml)
- Open an issue for bugs or feature requests

## Security Considerations

### Authentication

- Configure proper authentication for production use
- Use secrets for sensitive configuration
- Implement network policies to restrict access

### Network Security

- Use TLS for API communication
- Implement proper firewall rules
- Consider using service mesh for enhanced security

### Data Privacy

- Review data retention policies
- Implement data encryption at rest
- Ensure compliance with data protection regulations

## Performance Tuning

### Resource Limits

Adjust resource limits based on your workload:

```yaml
resources:
  requests:
    cpu: "200m"
    memory: "256Mi"
  limits:
    cpu: "1000m"
    memory: "1Gi"
```

### Concurrency

Tune scan concurrency:

```yaml
scanner:
  max_concurrent_scans: 20
  scan_timeout: "600s"
```

### Database Optimization

- Use connection pooling
- Implement proper indexing
- Monitor query performance

## Future Enhancements

Planned features include:
- Machine learning-based anomaly detection
- Integration with additional security tools
- Enhanced SPDX compliance
- Real-time behavioral monitoring
- Advanced reporting and analytics 