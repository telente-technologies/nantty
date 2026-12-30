# syntax=docker/dockerfile:1
# build context: repository root
FROM --platform=$BUILDPLATFORM node:26.13.0-alpine AS build
RUN npm install --global pnpm@11.24.0
WORKDIR /repo
COPY . .
RUN printf '\nallowUnusedPatches: true\n' >> pnpm-workspace.yaml
RUN pnpm install --frozen-lockfile --filter @nantty/social... \
    && pnpm --filter @nantty/social build

FROM node:26.13.0-alpine AS package
RUN npm install --global pnpm@11.24.0
WORKDIR /repo
COPY . .
RUN printf '\nallowUnusedPatches: true\n' >> pnpm-workspace.yaml
RUN pnpm install --frozen-lockfile --filter @nantty/social...
COPY --from=build /repo/services/typescript/social/src/generated /repo/services/typescript/social/src/generated
COPY --from=build /repo/services/typescript/social/dist /repo/services/typescript/social/dist
RUN pnpm --filter @nantty/social deploy --prod --legacy /out \
    && cp -r services/typescript/social/prisma services/typescript/social/prisma.config.ts /out/ \
    && cp -r services/typescript/social/dist /out/dist

FROM node:26.13.0-alpine
ENV NODE_ENV=production
WORKDIR /app
# The runtime only runs node; drop the bundled package managers (their own deps carry CVEs).
RUN rm -rf /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/corepack /opt/yarn-v* \
    /usr/local/bin/npm /usr/local/bin/npx /usr/local/bin/corepack /usr/local/bin/yarn /usr/local/bin/yarnpkg
COPY --from=package /out /app
USER node
EXPOSE 8105
CMD ["node", "--import", "tsx", "dist/server.js"]
