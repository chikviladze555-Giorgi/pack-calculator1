FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
COPY web/ /app/web/
RUN npm run build

FROM golang:1.23-alpine AS backend
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
COPY --from=frontend /app/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o /pack-calculator ./cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /
COPY --from=backend /pack-calculator /pack-calculator
EXPOSE 8080
ENV PORT=8080
ENTRYPOINT ["/pack-calculator"]
