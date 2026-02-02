FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/node_modules ./node_modules
COPY package.json ./

# Default to SSE transport for service deployment
ENV TRANSPORT=sse
ENV PORT=3000

EXPOSE 3000

ENTRYPOINT ["node", "dist/index.js"]
