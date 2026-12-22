# Build from the repository root with --build-arg APP=web (or another supported app).
FROM node:26.13.0-bookworm-slim AS build
WORKDIR /repo
RUN npm install --global pnpm@11.24.0
ARG APP
ENV NEXT_TELEMETRY_DISABLED=1 NANTTY_NEXT_STANDALONE=1
COPY . .
RUN case "$APP" in admin|ads|developer|sandbox|seller|studio|web|webapp) ;; *) exit 1 ;; esac \
    && pnpm install --frozen-lockfile --filter "{./apps/$APP}..."
# These public origins match the existing frontend CI builds for these portals.
RUN if [ "$APP" = developer ]; then \
      export NEXT_PUBLIC_SITE_URL=https://developers.nantty.com NEXT_PUBLIC_DOCS_SITE_URL=https://docs.nantty.com NEXT_PUBLIC_SANDBOX_PORTAL_URL=https://sandbox.nantty.com NEXT_PUBLIC_NANTTY_WEB_URL=https://nantty.com; \
    elif [ "$APP" = sandbox ]; then \
      export NEXT_PUBLIC_SITE_URL=https://sandbox.nantty.com NEXT_PUBLIC_DEVELOPER_PORTAL_URL=https://developers.nantty.com NEXT_PUBLIC_NANTTY_WEB_URL=https://nantty.com; \
    fi; \
    pnpm --filter "./apps/$APP" run build \
    && mkdir -p "apps/$APP/public" \
    && test -f "apps/$APP/.next/standalone/apps/$APP/server.js"

FROM node:26.13.0-bookworm-slim AS runtime
ARG APP
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0 APP_NAME=$APP
WORKDIR /app
COPY --from=build --chown=node:node /repo/apps/${APP}/.next/standalone ./
COPY --from=build --chown=node:node /repo/apps/${APP}/.next/static ./apps/${APP}/.next/static
COPY --from=build --chown=node:node /repo/apps/${APP}/public ./apps/${APP}/public
USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD node -e 'const path = ["admin", "webapp"].includes(process.env.APP_NAME) ? "/login" : "/"; fetch("http://127.0.0.1:3000" + path, {redirect: "manual", signal: AbortSignal.timeout(4000)}).then(r => process.exit(r.status >= 200 && r.status < 400 ? 0 : 1)).catch(() => process.exit(1))' 
CMD ["sh", "-c", "exec node apps/$APP_NAME/server.js"]
