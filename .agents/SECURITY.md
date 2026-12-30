# Security and deployment

## Deployment

- Serve network deployments over HTTPS through a trusted TLS terminator. Set
  `PRESSDESK_ENV` to a value other than `development` to require Secure cookies.
  Configure HSTS at the terminator.
- Keep the API, database, and storage directory inaccessible from untrusted
  networks. The example Compose configuration is for local development.
- Generate a random setup token of at least 32 characters. Remove it from the
  running environment after creating the first administrator.
- Restrict the data directory to the service account. Back up the database and
  files together and test restoration.
- Set `PRESSDESK_MAX_UPLOAD_BYTES` to a value between 1 and 20971520 to
  lower the default 20 MiB upload limit.

## Controls

The API checks permissions on the server. Sessions use random tokens stored as
digests, expire after eight hours, and use HttpOnly and SameSite=Strict cookies.
Passwords use Argon2id. Authentication writes are throttled by direct peer
address, and failed attempts also temporarily block existing accounts.

The application sends a restrictive content security policy, disables framing
and MIME sniffing, and restricts browser capabilities. Mutation requests require
the application header and an accepted content type. Uploaded files are
size-limited, checked by MIME signature, stored under generated names, and
downloaded through an authorized endpoint.

## Operational limits

The in-process throttle does not trust forwarded address headers. Behind a
reverse proxy, clients share the proxy's bucket. Configure additional
per-client rate limits at the trusted proxy for network deployments.

Signature detection does not scan files for malware. Treat attachments as
untrusted and use an organization-approved scanner where required. Independent
penetration testing and dependency vulnerability scanning remain necessary
before a production rollout.

Older audit entries may contain order content recorded before audit snapshot
minimization. Restrict audit access and review existing records under the
organization's retention policy.

JPEG and PNG uploads undergo bounded-dimension decoding before the final rename. PDF end markers and WebP container sizes are checked. Neither is a full content validator. Treat all downloaded material as untrusted.
