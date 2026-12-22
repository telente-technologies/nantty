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
