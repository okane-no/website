# Contact endpoint

Receives the form on okane.no/din-agent and emails each enquiry to hei@okane.no through Microsoft Graph. Replying to the email in Outlook answers the visitor.

| Path | What it does |
|---|---|
| `POST /api/kontakt` | Requires `arbeid` and `epost` (other fields are optional), validates the form, drops bots (honeypot field `nettsted`), allows 5 submissions per address per 10 minutes, sends the email, and redirects to `/takk` or back to the form with `?feil=` |
| `GET /api/healthz` | Liveness and readiness |

## Configuration

| Variable | Meaning |
|---|---|
| `GRAPH_TENANT_ID` | The okane.no Microsoft 365 tenant |
| `GRAPH_CLIENT_ID`, `GRAPH_CLIENT_SECRET` | The app registration that may send mail |
| `MAIL_SENDER` | The mailbox the email is sent as (`hei@okane.no`) |
| `MAIL_TO` | Where enquiries go (default `hei@okane.no`) |
| `MAIL_DRY_RUN` | `true` logs the enquiry instead of sending, for local previews |
| `LISTEN_ADDR` | Default `:8080` |

The service refuses to start without the Graph settings unless `MAIL_DRY_RUN=true`.

## One-time setup in Microsoft 365

1. In Entra ID, register an app named `okane-website-contact` and create a client secret.
2. Under API permissions, add Microsoft Graph → Application permissions → `Mail.Send`, and grant admin consent.
3. Limit the app to the one mailbox, so the secret cannot send as anyone else. In Exchange Online PowerShell:

```powershell
New-ManagementScope -Name "okane-website-contact" -RecipientRestrictionFilter "PrimarySmtpAddress -eq 'hei@okane.no'"
New-ServicePrincipal -AppId <client id> -ObjectId <enterprise app object id> -DisplayName "okane-website-contact"
New-ManagementRoleAssignment -App <client id> -Role "Application Mail.Send" -CustomResourceScope "okane-website-contact"
```

With the scoped role assignment in place, remove the tenant-wide `Mail.Send` consent from step 2 so only the scoped grant applies.

4. Create the Secret in the cluster:

```sh
kubectl -n ecommerce-test create secret generic website-api-graph \
  --from-literal=GRAPH_TENANT_ID=<tenant id> \
  --from-literal=GRAPH_CLIENT_ID=<client id> \
  --from-literal=GRAPH_CLIENT_SECRET=<secret>
```

## Run locally

```sh
MAIL_DRY_RUN=true go run .
```

`npm run dev` in the repo root proxies `/api` to it on port 8080.
