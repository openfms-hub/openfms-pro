FROM node:20-alpine AS builder
WORKDIR /app
ARG BUILD_COMMIT=unknown
ENV OPENFMS_BUILD_COMMIT=${BUILD_COMMIT}
COPY web/package.json web/package-lock.json* ./
RUN npm install
COPY web/ .
COPY VERSION ./VERSION
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY deploy/docker/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
