# Build from the repository root with --build-arg APP=web (or another supported app).
FROM node:26.13.0-bookworm-slim AS build
WORKDIR /repo
RUN npm install --global pnpm@11.24.0
ARG APP
ENV NEXT_TELEMETRY_DISABLED=1 NANTTY_NEXT_STANDALONE=1
COPY . .
# Filtered installs omit patches owned by other workspaces.
RUN printf '\nallowUnusedPatches: true\n' >> pnpm-workspace.yaml
RUN case "$APP" in admin|ads|developer|sandbox|seller|studio|web|webapp) ;; *) exit 1 ;; esac \
    && pnpm install --frozen-lockfile --filter "{./apps/$APP}..."
ARG NEXT_PUBLIC_SITE_URL
ARG NEXT_PUBLIC_DOCS_SITE_URL
ARG NEXT_PUBLIC_SANDBOX_PORTAL_URL
ARG NEXT_PUBLIC_DEVELOPER_PORTAL_URL
ARG NEXT_PUBLIC_NANTTY_WEB_URL
ARG NEXT_PUBLIC_API_URL
ARG NEXT_PUBLIC_WEBAPP_URL
ARG NEXT_PUBLIC_MARKETING_SITE_URL
ARG NEXT_PUBLIC_SELLER_WEB_URL
ARG NEXT_PUBLIC_ADS_MANAGER_URL
ARG NEXT_PUBLIC_GOOGLE_CLIENT_ID
ARG NEXT_PUBLIC_APPLE_CLIENT_ID
ARG NEXT_PUBLIC_TURNSTILE_SITE_KEY
ARG NEXT_PUBLIC_MAIL_DOMAIN
ARG NEXT_PUBLIC_APP_STORE_ID
ARG NEXT_PUBLIC_PLAY_PACKAGE
ARG NEXT_PUBLIC_ADS_CHECKOUT_HOSTS
# These origins are incorporated into Studio's generated CSP.
ARG STUDIO_API_URL
ARG STUDIO_LIVEKIT_URL
ARG STUDIO_REALTIME_URL
ARG STUDIO_WHIP_CONNECT_ORIGINS
RUN node containers/frontend/public-origins.cjs "$APP" \
    && pnpm --filter "./apps/$APP" run build \
    && mkdir -p "apps/$APP/public" \
    && test -f "apps/$APP/.next/standalone/apps/$APP/server.js"

FROM node:26.13.0-bookworm-slim AS runtime
ARG APP
ARG NANTTY_SOURCE_SHA=unknown
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0 APP_NAME=$APP NANTTY_SOURCE_SHA=$NANTTY_SOURCE_SHA
WORKDIR /app
COPY --from=build /repo/apps/${APP}/.next/standalone ./
COPY --from=build /repo/apps/${APP}/.next/static ./apps/${APP}/.next/static
COPY --from=build /repo/apps/${APP}/public ./apps/${APP}/public
COPY containers/frontend/runtime.cjs ./runtime.cjs
RUN mkdir -p "apps/${APP}/.next/cache" \
    && chown node:node "apps/${APP}/.next/cache"
USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD ["node", "/app/runtime.cjs", "--health"]
CMD ["node", "/app/runtime.cjs"]
