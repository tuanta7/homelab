# Keycloak User & Client Setup

## Realm & Roles

Open the realm dropdown at the top left, choose **Create realm**, and name it `homelab`. Do every following step inside this realm.

1. Under **Realm roles**, click **Create role** and create `admin`, then `user`.
2. Go to **Realm settings**, open the **User registration** tab, and under **Default roles** assign `user`. Every user, including imported LDAP users, gets it automatically.

Under **Users**, open `alice`, go to **Role mapping**, click **Assign role**, choose _Filter by realm roles_, and assign `admin`. Leave `bob` with only the default `user` role.

## Client

Go to **Clients**, then **Create client**:

1. **General:** Client type `OpenID Connect`, Client ID `mockservice`.
2. **Capability config:** Client authentication **On** (a confidential client). Authentication flow: only **Standard flow**. Turn off _Direct access grants_.
3. **Login settings:**
   - Valid redirect URIs: `http://localhost:3000/callback`
   - Valid post logout redirect URIs: `http://localhost:3000/`
   - Web origins: `+`

After saving, two more settings:

- **Advanced** tab, _Advanced settings_: set _Proof Key for Code Exchange Code Challenge Method_ to `S256`. Keycloak then rejects any request that does not use PKCE.
- **Credentials** tab: copy the _Client Secret_.

## Put the roles in the ID token

Go to **Clients**, `mockservice`, **Client scopes**, `mockservice-dedicated`.

Choose **Configure a new mapper** (or **Add mapper**, then **By configuration**), then **User Realm Role**:

| Setting             | Value   |
| ------------------- | ------- |
| Name                | `roles` |
| Token Claim Name    | `roles` |
| Multivalued         | On      |
| Add to ID token     | On      |
| Add to access token | On      |
| Add to userinfo     | On      |
