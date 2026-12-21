# Production frontend images

Build from the repository root using Docker, for example

```sh
docker build -f containers/frontend/Dockerfile --build-arg APP=web -t nantty-web .
docker run --rm -p 3000:3000 nantty-web
```

Supported apps are admin, ads, developer, sandbox, seller, studio, web and webapp.
The standalone build includes traced workspace dependencies, static assets and public files.
The Cloudflare export flags retain their existing behavior. Do not set them for container builds.

Next public environment values are compiled into the browser bundle. The example build uses
application defaults and the existing CI public portal origins. Deployment specific public
values require an explicit build configuration. Server credentials belong in the runtime
environment and must never be added to the image or build arguments. Backend connectivity
and authenticated routes require deployment configuration. The smoke job checks HTTP
startup only, allowing redirects and a missing root route.
