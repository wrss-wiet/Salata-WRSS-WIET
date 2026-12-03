# Build stage
FROM node:18-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci

# Copy source code
COPY . .
ARG VUE_APP_GOOGLE_CLIENT_ID=""
ARG VUE_APP_MICROSOFT_CLIENT_ID=""
ENV VUE_APP_GOOGLE_CLIENT_ID=$VUE_APP_GOOGLE_CLIENT_ID
ENV VUE_APP_MICROSOFT_CLIENT_ID=$VUE_APP_MICROSOFT_CLIENT_ID

RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
# Skrypt uruchamiany przez obraz nginx przy starcie: udostępnia index.html backendowi
COPY docker-entrypoint.d/40-share-index.sh /docker-entrypoint.d/40-share-index.sh
RUN sed -i 's/\r$//' /docker-entrypoint.d/40-share-index.sh && chmod +x /docker-entrypoint.d/40-share-index.sh
EXPOSE 8080

CMD ["nginx", "-g", "daemon off;"]
