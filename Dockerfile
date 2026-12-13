# Stage 1: Build the Svelte frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm ci

COPY frontend ./frontend
RUN cd frontend && npm run build

# Stage 2: Build the Go backend
FROM golang:1.27-alpine AS backend-builder
WORKDIR /app/backend

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/quiz ./cmd/quiz

# Stage 3: Minimal runtime image
FROM alpine:latest
WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=backend-builder /app/quiz ./quiz
COPY --from=frontend-builder /app/frontend/dist ./dist

ENV PORT=3000
ENV STATIC_DIR=/app/dist

EXPOSE 3000
CMD ["./quiz"]
