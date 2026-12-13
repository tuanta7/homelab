# Mock Service

| Variable                   | Default                                   |
| -------------------------- | ----------------------------------------- |
| `OIDC_CLIENT_SECRET`       | **required**                              |
| `OIDC_ISSUER`              | `http://192.168.1.37:8081/realms/homelab` |
| `OIDC_CLIENT_ID`           | `mockservice`                             |
| `REDIRECT_URL`             | `http://localhost:3000/callback`          |
| `POST_LOGOUT_REDIRECT_URL` | `http://localhost:3000/`                  |
| `LISTEN_ADDR`              | `:3000`                                   |

`OIDC_ISSUER` must be exactly the `iss` that Keycloak puts in its tokens. That is the URL the browser uses (`http://192.168.1.37:8081/...`), because `KC_HOSTNAME` sets no port and Keycloak takes the port from the request.
