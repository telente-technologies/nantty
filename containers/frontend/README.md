# Production frontend images

Build from the repository root using Docker, for example

```sh
docker build -f containers/frontend/Dockerfile --build-arg APP=web -t nantty-web .
docker run --rm -p 3000:3000 nantty-web
```

Supported apps are admin, ads, developer, sandbox, seller, studio, web and webapp.
The standalone build includes traced workspace dependencies, static assets and public files.
The Cloudflare export flags retain their existing behavior. Do not set them for container builds.

Next public environment values are compiled into the browser bundle. Developer and sandbox
builds require explicit HTTPS origins via the corresponding NEXT_PUBLIC_* Docker build
arguments. Supply the intended environment's origins when building; CI uses reserved
example.test origins for smoke tests only. Rebuild images when public origins change.
Server credentials belong in the runtime
environment and must never be added to the image or build arguments. Backend connectivity
and authenticated routes require deployment configuration. The smoke job checks HTTP
startup only, allowing redirects and a missing root route.

For web, supply `NEXT_PUBLIC_API_URL` when the browser connects to a separate API
origin. For Studio, supply `STUDIO_REALTIME_URL` and `STUDIO_WHIP_CONNECT_ORIGINS`
when using external realtime and WHIP endpoints. Studio's preview frame origin
comes from `NEXT_PUBLIC_WEBAPP_URL`. These values affect the generated CSP and
must be supplied as build arguments. Use public endpoints only. Other public
client settings for the supported apps are also exposed as Docker build arguments.
Runtime-only backend URLs and secrets must be passed to the running container.
Admin requires `ADMIN_API_URL`, `ADMIN_ORIGIN`, `ADMIN_SESSION_SECRET` and
`ADMIN_IP_ALLOWLIST` at startup. Configure a restricted allowlist and a trusted
proxy that overwrites forwarded client addresses.
