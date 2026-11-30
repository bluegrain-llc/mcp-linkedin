# Protocol evidence

## Play artifact

The connected phone reports `com.linkedin.android`, version 4.1.1276, code 218400, installed by `com.android.vending`. The base APK and three device-specific split APKs were pulled after installation. [Provenance](../research/play-provenance.json) records each hash. Base SHA-256:

`392506632957f74bc68c7491925d0a461979cb2154621d52b18c56ae5d2bee54`

Android build-tools apksigner passed v3 verification for all four files. Signer certificate SHA-256:

`3b6a403ca91d56ab854517720203176640816d3f923f92cca16138f5cc3d0727`

The source-stamp certificate is recorded separately; it is not a second APK signer. [Signature results](../research/play-signatures.json) include all files. The verifier JAR fingerprint is recorded in [APK evidence](../research/play-apk-evidence.json).

JADX 1.5.7 was used with a bounded heap and targeted classes from individual DEX files. Some methods required simple-mode inspection or remained incomplete. This is partial decompilation, not complete source recovery. APKs and generated application code remain local and are excluded from distributions.

## Native authentication

[Native authentication evidence](../research/play-native-auth.json) records the protocol and fingerprints of nine inspected classes.

| Observation | Inspected class | Implementation |
| --- | --- | --- |
| Native password authentication posts to `/uas/authenticate` | `liauthlib/LiAuthImpl` | Direct form-encoded HTTP POST |
| Form has `session_key`, `session_password`, `rememberMeOptIn`, and cookie pairs | `LiAuthImpl`, `growth/login/LoginRepository` | Preserve exact password; disable remember-me opt-in |
| Generic library gets CSRF via HttpStack; flagship implementation creates it locally | `liauthlib/network/NetworkUtils`, `infra/modules/AuthModule` | Local CSRF generation, without a bootstrap GET |
| CSRF is `ajax:` plus a 19-digit absolute signed random long; MIN_VALUE maps to MAX_VALUE | `networking/cookies/CsrfCookieHelper` | Secure local randomness with the observed format |
| Auth wrapper sends `User-Agent: ANDROID OS` and `X-LI-User-Agent` with app/hardware version | `liauthlib/network/impl/AuthHttpStackWrapper`, `NetworkUtils` | Native authentication headers |
| Default networking adds installation UUID, tracking JSON, locale, CSRF | `networking/util/HeaderUtil`, `XLiTrackHeader`, `Installation`, `LinkedInNetwork` | Persist device profile and UUID per alias |
| Auth tracking helper and network tracking JSON have different layouts | `NetworkUtils`, `XLiTrackHeader` | Use the flagship network layout: numeric build code, SDK level, display fields, deviceId |
| Authentication can return challenge URL/ID and login result | `LiAuthImpl` | Detect and stop, without launching its WebView fallback |

The app itself can open an embedded WebView for certain challenges. This MCP implements the direct native request layer and reports those challenges as unsupported; it does not open a browser or bypass them.

A new native session is retained only after its cookies succeed on `me` with a recognized member identity. The client does not infer successful login from HTTP 200, a cookie alone, or a local MCP connection.

## Voyager and Messenger

[Protocol metadata](../research/play-protocol.json) records query identifiers and wrapper fields.

| Observation | Inspected class | Implementation |
| --- | --- | --- |
| Global API root is `/voyager/api/` | `infra/shared/Routes` | Fixed LinkedIn origin and observed root |
| Rest.li protocol is 2.0.0 | `infra/network/NetworkClientConfigurator` | Observed version header |
| CSRF header uses JSESSIONID | `networking/cookies/LinkedInHttpCookieManager` | Unquoted token header and cookie |
| Current inbox/messages use persisted GraphQL queries | `messenger/data/graphql/MessengerGraphQLClient`, network stores | Version-pinned query IDs and observed variable names |
| GraphQL adds `x-li-graphql-pegasus-client: true` | `graphqldatamanager/GraphQLRequestBuilder` | Request header |
| Rest.li variables escape string punctuation once and retain structural punctuation | `data/lite/restli/DataEncoder`, `DataCodecConstants`, `AndroidUriCodec` | Single escaping pass, opaque cursors preserved |
| Current sends use `voyagerMessagingDashMessengerMessages?action=createMessage` | `MessageWriteNetworkStoreImpl`, `BaseRoute` | Current Messenger POST route |
| Wrapper includes mailboxUrn, message, trackingId, dedupeByClientGeneratedToken | create-message coroutine | Prepared existing-conversation text send |
| Origin token is UUID text; tracking ID maps UUID bytes directly to characters | `MessageUUIDUtils`, `UUIDUtilsImpl`, `data/lite/BytesUtil` | UUID origin plus 16-character Latin-1 byte mapping |
| Send response is a Message with entityUrn | create-message coroutine, generated `messenger/Message` | Require current-message acknowledgement |

The minimal text-only Message body is inferred from the generated model and wrapper. Backend acceptance has not been verified. GraphQL endpoint composition, response normalization, required optional fields, and mailbox discovery still require live account evidence. Static route presence does not establish working feature support.

## Limits and live results

The runtime is an independent Go HTTP client. It reproduces observed request-layer fields, while Android runtime integrity, Cronet's TLS behavior, protobuf streams, and challenge completion remain outside the implementation. Further extraction recovered Cronet's default UA formatter, so ordinary API requests now use its profile and authentication alone uses `ANDROID OS`. The client explicitly negotiates the app's mobile debug JSON branch and sends symbol table `voyager-22259`. Unknown AppConfig mpName/mpVersion values are omitted. See the [complete specification](api/client-api-specification.md) for full inventories, transport distinctions, and branch-analysis limits.

No account-backed request has succeeded yet. An unauthenticated GET probe returned HTTP 200 JSON without an authenticated session. No password was submitted. Local tests use controlled responses and separately verify a real MCP subprocess.

Record a dated live result per feature before claiming compatibility. A successful identity request alone does not verify Messenger reads, sending, feed, or profiles.

## Earlier regional mirror

Before Play installation, an APKPure mirror supplied regional version 6.1.1, code 111206000, SHA-256 `374d90477a2d2249498ba081742e297e38ec60218784e634dd760d77e899f3cd`. Its root was `/zephyr/api/`. It passed v1/v2 signature verification and its signer matches the Play artifact. [Historical metadata](../research/apk-evidence.json) is retained for provenance. Current global root, authentication, and Messenger observations come from the Play artifact above.
