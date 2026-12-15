---
title: Getting Started
nav_order: 2
---

# Getting Started

## Installation

### Docker compose

Meerkat CRM ships as a single all-in-one image that bundles the frontend and backend into one container, published in the github registry as `ghcr.io/fbuchner/meerkat-crm`.
Images are available for linux/amd64 and linux/arm64.

You can use either the `:latest` tag or a specific version (e.g. `:0.9` or `:0.9.1`).

Copy the [sample docker compose file](https://github.com/fbuchner/meerkat-crm/blob/main/docker-compose.yml) as well as [sample env file](https://github.com/fbuchner/meerkat-crm/blob/main/.env.example) and rename the env file to `.env`.

After adjusting the environment variables as needed you can run:
```docker compose up -d```

### Environment variables

| Variable | Description |
|---|---|
| `JWT_SECRET_KEY` | Random string used for JWT signing (minimum 32 characters) |
| `FRONTEND_URL` | Used for CORS headers. Wildcard (`*`) is allowed but not recommended for production use |
| `RESEND_API_KEY` | API key for [Resend](https://resend.com), used to send e-mail notifications. The generous free tier is more than enough for any personal setup |
| `RESEND_FROM_EMAIL` | Sender e-mail address for Resend, needs to be configured in Resend |
| `SMTP_HOST` | SMTP server hostname, used to send e-mail notifications via your own mail server (alternative or in addition to Resend) |
| `SMTP_PORT` | SMTP server port (default `587`; use `465` with `SMTP_USE_TLS=true`) |
| `SMTP_USERNAME` | SMTP auth username (leave empty for unauthenticated relays) |
| `SMTP_PASSWORD` | SMTP auth password |
| `SMTP_FROM_EMAIL` | Sender e-mail address for SMTP |
| `SMTP_USE_TLS` | Set to `true` for implicit TLS (port 465); otherwise STARTTLS is used |
| `CARDDAV_ENABLED` | When set to `true` the application acts as a CardDAV server which allows contacts to be synced with your phone |
| `DISABLE_REGISTRATION` | When set to `true`, new user registration is disabled (existing users can still log in). Default is `false` |
| `DATA_PATH` | Host directory where the database file should be stored |
| `PHOTOS_PATH` | Host directory where the contact photos should be stored |
| `JWT_EXPIRY_HOURS` | Token expiry, i.e. after how many hours you will need to sign into the application again. Default is 96 hours (4 days) |
| `OIDC_PROVIDER_URL` | Issuer URL of your OIDC provider (i.e. endpoint URI for your provider). Required to enable SSO |
| `OIDC_CLIENT_ID` | OAuth2 client ID registered with your OIDC provider |
| `OIDC_CLIENT_SECRET` | OAuth2 client secret registered with your OIDC provider |
| `OIDC_AUTO_PROVISION` | When `true`, a new account is automatically created on first SSO login. Default is `false` |
| `OIDC_TRUST_EMAIL` | When `true`, skips the `email_verified`  requirement when linking an OIDC identity to an existing account by email. Safe to enable for self-hosted providers (e.g. Authentik) where you control all user accounts. Default is `false` |
| `REMINDER_TIME` | Time of day at which reminder emails are sent, in `HH:MM` format (24-hour). Default is `12:00` |
| `REMINDER_TIMEZONE` | Timezone used for scheduling reminder emails. Must be a valid [IANA timezone name](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) (e.g. `Europe/Berlin`). Default is `UTC` |

SSO is disabled unless all three of `OIDC_PROVIDER_URL`, `OIDC_CLIENT_ID`, and `OIDC_CLIENT_SECRET` are set.

Other variables are found in the [sample env file](https://github.com/fbuchner/meerkat-crm/blob/main/.env.example).

The backend process runs as a non-root user (default UID/GID 1001), and a startup script chowns the data and photo directories to that user. Run `id` on your host to find your UID and GID and set them as `PUID`/`PGID` in your `.env` file if you prefer folders to be owned by your host user (optional).

## Post-Installation Setup

When running Meerkat-CRM you can access the application under the specified port (default is `7300`). 
To get started you need to register a user. The first user will automatically receive administrator rights and can access the read-only administration panel from the sidebar. Admin-only settings and user management remain under Settings.

## Backup

Back up both the SQLite database and the profile photos. A backup is only real
after you have practiced restoring it.

- **Database:** `DATA_PATH/meerkat.db` (the only source of truth for CRM data).
- **Profile photos:** the contents of `PHOTOS_PATH` (`photos/`).
- **Built-in backup zip:** the app can create `historial-YYYY-MM-DD_HHMMSS.zip`
  containing `meerkat.db` and `photos/`. The automatic pre-upgrade snapshot
  (`pre-upgrade-vNNN-to-vMMM-*.db`) contains **only the database**, not photos.

Store copies on a separate device or location. Keep several recent backups.

## Restore

Use this for a broken PC, disk failure, or a bad manual change. Do not "fix" a
production database with ad-hoc scripts before taking a copy.

1. **Stop the app** (or the Docker container).
2. **Preserve the current state** before touching it:
   - copy `meerkat.db` to `meerkat.db.broken-YYYYMMDD` (or keep the whole
     `data/` folder).
3. **Restore the database**:
   - from a backup zip: extract `meerkat.db` into `DATA_PATH/`;
   - from a plain DB copy/snapshot: copy it to `DATA_PATH/meerkat.db`.
4. **Restore photos** (if needed): copy the backed-up `photos/` contents back to
   `PHOTOS_PATH/`.
5. **Start the app** and verify: log in, open a few contacts/notes, and check
   `/health` reports an up-to-date schema.
6. Keep the `.broken` copy until you are confident the restored data is correct.

If startup fails after an update with a *dirty schema* error, follow the
recovery steps in [Upgrades](upgrades.md) and use the named pre-upgrade
snapshot. That snapshot restores the database; restore photos separately if they
were affected.

**Rule:** test a restore periodically in a temporary folder or test machine. A
backup that has never been restored is not a proven backup.
