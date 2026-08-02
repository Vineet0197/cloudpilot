FROM node:22-alpine AS deps

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

FROM node:22-alpine AS builder

WORKDIR /app

ARG NEXT_PUBLIC_CLOUDPILOT_API_URL=http://localhost:8001
ENV NEXT_PUBLIC_CLOUDPILOT_API_URL=${NEXT_PUBLIC_CLOUDPILOT_API_URL}

COPY --from=deps /app/node_modules ./node_modules
COPY . .

RUN npm run build

FROM node:22-alpine AS runtime

WORKDIR /app

ENV NODE_ENV=production
ENV HOSTNAME=0.0.0.0
ENV PORT=3000

RUN addgroup -S cloudpilot && adduser -S -G cloudpilot cloudpilot

COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static

USER cloudpilot

EXPOSE 3000

CMD ["node", "server.js"]
