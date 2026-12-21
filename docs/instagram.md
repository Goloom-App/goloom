# Schedule an Instagram feed photo

Experimental integration. [Live verification #243](https://github.com/Goloom-App/goloom/issues/243) still requires an authorized Professional account. The implementation uses Instagram Login with an operator-owned app and Graph API v25.0. It requests only `instagram_business_basic` and `instagram_business_content_publish`. It does not use Facebook Page credentials or request messaging permissions.

## Configure the server

Use a permanent, private `ENCRYPTION_KEY` of at least 32 characters on every replica. Keep the existing key when upgrading. The development fallback disables public photo delivery. Set these environment variables and restart Goloom.

```dotenv
PUBLIC_BASE_URL=https://goloom.example.org
INSTAGRAM_MEDIA_BASE_URL=https://photos.example.org
```

For the Traefik Compose deployment, put the settings in `.env` and recreate the app container with `docker compose --env-file .env -f docker-compose-traefik.yml up -d --force-recreate app`. The service passes through all three `INSTAGRAM_*` variables. If the browser returns to a separate frontend, list its exact origins in `INSTAGRAM_RETURN_ORIGINS` (comma-separated). By default only the origin of `PUBLIC_BASE_URL` is accepted. CORS settings and wildcards do not grant redirect permission.

The media origin must be publicly reachable over HTTPS with a trusted certificate. It can be the Goloom origin. Specify only the origin, without a path. Goloom checks its format but cannot test reachability from Meta.

For a LAN deployment, forward only GET and HEAD on `/v1/instagram/photo` from the public photo host. Preserve the query string, disable caching, and omit query strings from proxy and tracing logs. Keep the team media library and preview routes behind authentication. Every serving replica needs the same database, media files and encryption key. Do not put an interactive login in front of this one route.

Goloom creates an encrypted grant when the scheduler runs. Anyone holding it can fetch that JPEG for ten minutes. The server verifies team, item, stored digest and expiration on each request. A request without a grant should return 404.

## Connect an account

1. In the [Meta app dashboard](https://developers.facebook.com/apps/), configure [Instagram Login](https://developers.facebook.com/documentation/instagram-platform/instagram-api-with-instagram-login/business-login). Use the Instagram app ID and secret. Assign the test account an eligible app role and accept the invitation. Check [App Review](https://developers.facebook.com/documentation/instagram-platform/app-review) requirements before onboarding accounts outside your app roles.
2. Register the exact redirect `https://goloom.example.org/v1/oauth/instagram/callback`. This defaults to `PUBLIC_BASE_URL` plus the callback path. If your proxy uses a different path, set `INSTAGRAM_REDIRECT_URI` to the registered URL. Keep the callback on the same HTTPS host as the API that starts login. Exclude its query string from logs.
3. In Goloom's admin provider settings, select Instagram, name the app, and enter the client ID and secret under advanced configuration. Goloom stores the secret and account tokens encrypted.
4. As a team editor or owner, open Accounts, select Instagram and the registered app, then authorize a Business or Creator account in the same browser. Repeat with the same app and Instagram account to reconnect without replacing scheduled targets.

Goloom exchanges the authorization code for a long-lived token and uses the returned expiry. Publishing checks renewal within seven days of expiry. The account health job also checks accounts due within 48 hours. If authorization expires or Meta reports revocation during publication, reconnect before retrying.

## Schedule and verify

Only public visibility is supported. Select Instagram alone or alongside another destination. Leave exactly one team-library JPEG selected for Instagram after per-account exclusions. Use up to 8 MiB, a width-to-height ratio from 4:5 through 1.91:1 and a caption of up to 2,200 Unicode code points. Other destinations retain their own limits.

For the live check, schedule a recognizable test image a few minutes ahead. Verify that Meta fetches the photo, one post appears on the intended account, and the target records a media ID and permalink. Check that the grant stops working after ten minutes. Never paste grants, OAuth codes or tokens into issues.

Goloom checks quota, creates a container and waits for readiness before [publishing](https://developers.facebook.com/documentation/instagram-platform/content-publishing). For a container failure check public routing, TLS, caching and image format. A missing permalink after a confirmed publication leaves the target posted. If the publication outcome is unknown, the target remains in processing for reconciliation. Check the Instagram feed before taking any manual action to avoid a duplicate.
