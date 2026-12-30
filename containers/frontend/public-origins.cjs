const required = {
  developer: ["NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_DOCS_SITE_URL", "NEXT_PUBLIC_SANDBOX_PORTAL_URL", "NEXT_PUBLIC_NANTTY_WEB_URL"],
  sandbox: ["NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_DEVELOPER_PORTAL_URL", "NEXT_PUBLIC_NANTTY_WEB_URL"],
};

function validateOrigins(app, env) {
  for (const key of required[app] ?? []) {
    let url;
    try { url = new URL(env[key]); } catch { throw new Error(`Missing or invalid ${key}`); }
    if (url.protocol !== "https:" || url.username || url.password || url.pathname !== "/" || url.search || url.hash) {
      throw new Error(`${key} must be an HTTPS origin`);
    }
  }
}

module.exports = { validateOrigins };
if (require.main === module) validateOrigins(process.argv[2], process.env);
