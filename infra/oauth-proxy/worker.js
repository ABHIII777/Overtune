const GOOGLE_TOKEN_ENDPOINT = "https://oauth2.googleapis.com/token";

export default {
  async fetch(request, env) {
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "method_not_allowed" }), {
        status: 405,
        headers: { "Content-Type": "application/json" },
      });
    }

    const url = new URL(request.url);
    if (url.pathname !== "/" && url.pathname !== "/token") {
      return new Response(JSON.stringify({ error: "not_found" }), {
        status: 404,
        headers: { "Content-Type": "application/json" },
      });
    }

    if (!env.GOOGLE_CLIENT_ID || !env.GOOGLE_CLIENT_SECRET) {
      return new Response(JSON.stringify({ error: "server_misconfigured" }), {
        status: 500,
        headers: { "Content-Type": "application/json" },
      });
    }

    const rawBody = await request.text();
    const params = new URLSearchParams(rawBody);

    const clientId = params.get("client_id") || "";
    if (clientId !== env.GOOGLE_CLIENT_ID) {
      return new Response(JSON.stringify({ error: "invalid_client" }), {
        status: 401,
        headers: { "Content-Type": "application/json" },
      });
    }

    const grantType = params.get("grant_type") || "";
    if (grantType !== "authorization_code" && grantType !== "refresh_token") {
      return new Response(JSON.stringify({ error: "unsupported_grant_type" }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      });
    }

    if (grantType === "authorization_code") {
      const redirectUri = params.get("redirect_uri") || "";
      if (!redirectUri.startsWith("http://127.0.0.1:")) {
        return new Response(JSON.stringify({ error: "invalid_redirect_uri" }), {
          status: 400,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (!params.get("code") || !params.get("code_verifier")) {
        return new Response(JSON.stringify({ error: "invalid_request" }), {
          status: 400,
          headers: { "Content-Type": "application/json" },
        });
      }
    } else if (!params.get("refresh_token")) {
      return new Response(JSON.stringify({ error: "invalid_request" }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      });
    }

    // Inject client_secret server-side and forward to Google's token endpoint.
    params.set("client_secret", env.GOOGLE_CLIENT_SECRET);

    const upstream = await fetch(GOOGLE_TOKEN_ENDPOINT, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: params.toString(),
    });

    const respBody = await upstream.text();
    return new Response(respBody, {
      status: upstream.status,
      headers: { "Content-Type": "application/json" },
    });
  },
};
