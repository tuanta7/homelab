# IAM Demo

```mermaid
flowchart LR
    user([User])
    kong[Kong]
    service[Mock Service]
    keycloak[Keycloak]
    signoz[SigNoz]
    ldap[OpenLDAP]

    user -- HTTP / htmx requests --> kong
    kong -- proxy --> service
    kong -- validate token --> keycloak
    service -- login redirect --> keycloak
    keycloak -- tokens --> service
    keycloak -- user federation --> ldap

    kong -. logs .-> signoz
    kong -. Prometheus metrics .-> signoz
    service -. logs .-> signoz
    keycloak -. logs .-> signoz
```

## Authorization Code + LDAP

Only Keycloak talks to LDAP. The app gets a short-lived, one-time `code` through the browser (the front channel). It swaps the code for tokens in a direct server-to-server call to the token endpoint (the back channel), authenticated with the client secret.

- **State** ties the callback to the login this browser started, which prevents login CSRF. **`nonce`** is copied into the ID token, which prevents ID token replay.
- **PKCE** (`code_challenge` / `code_verifier`) makes a stolen code useless without the verifier. The app sends all three, as Keycloak recommends even for confidential clients.

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Mock Service (client, :3000)
    participant K as Keycloak
    participant L as OpenLDAP

    B->>A: GET /login
    A->>A: create state, nonce, PKCE code_verifier, keep them in the session
    A-->>B: 303 to Keycloak /auth endpoint
    B->>K: show the login page
    B->>K: POST username/password
    K->>L: bind as the user (LDAP user federation)
    L-->>K: OK + attributes (uid, mail, cn, sn)
    K->>K: link/import the user, attach the realm roles assigned in Keycloak
    K-->>B: 302 to redirect_uri?code=...&state=...
    B->>A: GET /callback?code&state
    A->>A: check state against the session
    A->>K: POST /token (code, code_verifier, client_id + client_secret), back channel
    K-->>A: id_token, access_token, refresh_token
    A->>A: verify id_token (JWKS signature, iss, aud, exp, nonce), read the roles claim
    A-->>B: new session cookie, 303 to /
```
