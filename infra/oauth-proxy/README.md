# Overtune OAuth Token-Exchange Proxy (Cloudflare Worker)

This worker keeps `GOOGLE_CLIENT_SECRET` out of the distributed macOS `.dmg` while supporting PKCE `authorization_code` and `refresh_token` exchanges with Google.

## Deploy

1. Install Wrangler and authenticate:
   ```bash
   npm install -g wrangler
   wrangler login
   ```
2. Store your Google OAuth Client Secret as an encrypted Cloudflare Worker secret:
   ```bash
   cd infra/oauth-proxy
   wrangler secret put GOOGLE_CLIENT_SECRET
   ```
3. Deploy the worker:
   ```bash
   wrangler deploy
   ```
   Copy the deployed `https://overtune-oauth-proxy.<your-subdomain>.workers.dev` URL.
4. Build the Overtune macOS release pointing to your proxy:
   ```bash
   go build -tags production -trimpath -buildvcs=false \
     -ldflags="-w -s -X overtune/internal/auth.DefaultGoogleTokenProxyURL=https://overtune-oauth-proxy.<your-subdomain>.workers.dev/token" \
     -o bin/overtune .
   ```
