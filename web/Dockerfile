FROM node:24 AS build-web
USER node
WORKDIR /web
COPY --chown=node:node package.json package-lock.json .babelrc babel.config.js craco.config.js tsconfig.json ./
COPY --chown=node:node i18n ./i18n
COPY --chown=node:node packages ./packages
COPY --chown=node:node public ./public
COPY --chown=node:node scripts ./scripts
COPY --chown=node:node src ./src

RUN npm config set fetch-retries 3 && \
    npm config set fetch-retry-mintimeout 600000 &&  \
    npm config set fetch-retry-maxtimeout 1200000 && \
    npm config set fetch-timeout 1800000 && \
    npm ci --ignore-scripts && \
    npm run :generate:theme && \
    npm run build
