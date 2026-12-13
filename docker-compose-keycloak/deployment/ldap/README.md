# LDAP Setup

OpenLDAP with phpLDAPadmin, started together with Keycloak by `make up`. `make down` wipes all data, including LDAP; on the next start only the entries in `bootstrap.ldif` come back.

- LDAP: `ldap://localhost:389` (from Keycloak: `ldap://openldap:389`)
- UI: http://localhost:8083, log in with the full DN `cn=admin,dc=example,dc=org` and `LDAP_ADMIN_PASSWORD` (default `admin`)

## Creating entries

There are two ways to create an entry in the UI:

- The `[Create Entry]` item in the tree. It only appears inside a node that can be expanded, i.e. one that already has children.
- The **Create Child Entry** button (sitemap icon) at the top of an entry's page. Click the entry's name in the tree to open its page. Use this for an empty OU such as a new `ou=people`.

In the create form, either pick a template or pick a structural objectClass and fill in the attributes yourself.

To create the OUs yourself:

1. Open `dc=example,dc=org` and create a child entry.
2. Choose `organizationalUnit` in the objectClass dropdown, leave the template
   empty, and set `ou` to `people`.
3. Repeat for `groups`.

Users and groups work the same way:

- User: objectClass `inetOrgPerson` under `ou=people`. Fill in `uid`, `cn`, `sn` and `userPassword` (hash: SSHA). This skips the Linux account setup (`posixAccount`, which needs a `posixGroup` for its GID) that the "Generic: User Account" template forces on you.
- Group: objectClass `groupOfNames` (or the "Generic: Group of Names" template) under `ou=groups`. Fill in `cn` and at least one `member`, written as the user's full DN.

Always use SSHA (or Clear) for passwords. The UI defaults to ARGON2ID, which this OpenLDAP version (2.4) does not support, so that user cannot log in.

To move an entry created in the wrong place, use Copy/Move on its page.

The one thing you can't create in the UI is `cn=admin`, because you need it to log in in the first place. That entry has to stay in the bootstrap.

Its password cannot be changed in the UI either: it is the root password, stored in the server config (`cn=config`), not on the `cn=admin` entry. To change it, set `LDAP_ADMIN_PASSWORD` in `deployment/.env` and run `make down && make up` (this wipes all data, Keycloak's included). phpLDAPadmin reads the same variable, so it stays in sync.

## Keycloak LDAP User Federation

Go to **User federation**, then **Add LDAP providers**.

Keycloak reaches LDAP at `openldap:389` because both containers are on `keycloak-network`.

| Setting                 | Value                                                                |
| ----------------------- | -------------------------------------------------------------------- |
| Vendor                  | Other                                                                |
| Connection URL          | `ldap://openldap:389` (click _Test connection_)                      |
| Bind type               | simple                                                               |
| Bind DN                 | `cn=admin,dc=example,dc=org`                                         |
| Bind credentials        | `LDAP_ADMIN_PASSWORD` (default `admin`; click _Test authentication_) |
| Edit mode               | `READ_ONLY`                                                          |
| Users DN                | `ou=people,dc=example,dc=org`                                        |
| Username LDAP attribute | `uid`                                                                |
| RDN LDAP attribute      | `uid`                                                                |
| UUID LDAP attribute     | `entryUUID`                                                          |
| User object classes     | `inetOrgPerson, organizationalPerson`                                |
| Search scope            | One Level                                                            |
| Import users            | On                                                                   |

Save then choose **Action** (top right) and **Sync all users**.

It should report the users as imported, and they will show up under **Users**. The default mappers are enough.

- username ← `uid`
- first name ← `cn`
- last name ← `sn`
- email ← `mail`
