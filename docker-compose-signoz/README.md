# SigNoz Dev

## Docker Network drivers

By default, Docker bridge networking with published ports exposes the service on all host network interfaces, including the LAN interface.

```yaml
ports:
  - "8080:8080"
```

Typically binds to 0.0.0.0:8080