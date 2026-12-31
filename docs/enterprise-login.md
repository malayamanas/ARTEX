# PurpleSpider enterprise sign-in

Sign in as an administrator and open **System → Settings**. Use **Enterprise sign-in** to configure providers and **User accounts** to provision accounts or change access. The built-in PurpleSpider account remains a local recovery administrator.

## Configure sign-in

Serve the UI and API at the same HTTPS origin and preserve the browser's Origin header. In **Public HTTPS origin**, enter the exact public origin without a trailing slash. Provider changes take effect when saved. Check `GET /api/auth/status` for the enabled flags, then sign in with a linked test account to verify the provider.

### SAML 2.0

Enable SAML and paste the trusted IdP's single EntityDescriptor XML. Include signing certificates and an HTTPS HTTP-Redirect endpoint. Verify the metadata with the IdP administrator before saving it and replace it when the signing certificate rotates.

| IdP setting | Example |
| --- | --- |
| SP entity ID and metadata URL | `https://console.example.org/api/auth/saml/metadata` |
| Reply URL (ACS), HTTP POST | `https://console.example.org/api/auth/saml/acs` |
| Start page | `https://console.example.org/login` |
| NameID | Persistent, stable and unique per user |

Use SP-initiated login with unsigned Redirect requests, signed assertions and unencrypted responses over HTTPS. Preserve RelayState. IdP-initiated login and single logout are unsupported. The login attempt expires after five minutes. The browser has one minute after the callback to finish the exchange. Keep the handshake on one server instance. Restarting or saving provider settings cancels pending handshakes.

### LDAPS and Active Directory

Enable LDAPS and enter the LDAPS URL, provider ID, base DN and login attribute. The hostname must match the certificate. For private PKI, install its CA in the PurpleSpider runtime trust store. Use a read-only search account or leave both bind fields blank if the directory permits anonymous search. The search must return exactly one entry. PurpleSpider verifies the supplied password by binding as that entry.

Leave the password field blank to retain the saved password for the same server, provider ID and bind DN. To switch to anonymous search, clear both bind fields. Choose a stable provider ID for each directory and use a new ID when replacing it with an unrelated directory.

## Add accounts and assign roles

In **User accounts**, enter a username and choose a sign-in method and role. Local users sign in with their username and initial password. To provision an enterprise user, verify the immutable identity subject with the identity administrator and enter it in the form.

| Sign-in method | Immutable subject |
| --- | --- |
| SAML | Persistent NameID |
| LDAPS with `uid` | Exact `entryUUID` value |
| LDAPS with `sAMAccountName` | Lowercase hex of the 16 raw `objectGUID` bytes in LDAP order, without separators |

PurpleSpider links external sign-in by provider ID and immutable subject. It does not register unlinked users automatically, link by email or username, or import directory groups.

| Role | Access |
| --- | --- |
| Administrator | Instance settings, providers, accounts, permissions and all operator capabilities |
| Operator | Shared engagement operations, including task and chat workflows and evidence |
| Viewer | Read access to selected task, asset and finding views |

Existing accounts retain their credentials and identity links. The recovery account receives Administrator access and existing regular accounts receive Operator access. Access is scoped to the instance. Changing a role or account status, or resetting a regular local account's password, revokes that account's sessions. Administrators can disable and re-enable accounts. Users change their own local password from the profile menu.

## Existing file-based installations

The server uses `enterprise-auth.json` and `saml-idp.xml` in the JWT key directory as its initial provider configuration. The first save in System Settings writes `enterprise-auth-managed.json` in that same private directory. Managed settings take precedence on subsequent starts, including when both providers are disabled. Back up the file with the key directory and restrict access to the service account. The bind password is never returned through the settings API.

To disable new external sign-ins, turn off the provider and save. To terminate a departing user's sessions, disable the account in PurpleSpider. Signing out of PurpleSpider leaves the IdP session intact.
