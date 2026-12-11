# SigNoz Dev

By default, Docker bridge networking with published ports exposes the service on all host network interfaces. An `"8080:8080"` port mapping typically binds to 0.0.0.0:8080, which expose the service to LAN.

## Authentication

Reference: [Authentication Model](https://signoz.io/blog/auth-model-opentelemetry)