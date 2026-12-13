# IAM Demo

```mermaid
flowchart LR
    user([User])
    kong[Kong]
    service[Mock Service]
    keycloak[Keycloak]
    signoz[SigNoz]

    user -- HTTP / htmx requests --> kong
    kong -- proxy --> service
    kong -- validate token --> keycloak
    service -- login redirect --> keycloak
    keycloak -- tokens --> service

    kong -. logs .-> signoz
    kong -. Prometheus metrics .-> signoz
    service -. logs .-> signoz
    keycloak -. logs .-> signoz
```
