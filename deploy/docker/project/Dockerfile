FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.work go.work.sum ./

COPY platform/go.mod platform/go.sum ./platform/
COPY shared/go.mod shared/go.sum ./shared/
COPY project/go.mod project/go.sum ./project/
COPY iam/go.mod iam/go.sum ./iam/


RUN go mod download

COPY platform ./platform
COPY shared ./shared
COPY iam ./iam
COPY project ./project


RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-project ./project/cmd/main.go


FROM alpine:3.21.3

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

USER appuser

COPY --from=builder /app/app-project .
COPY --from=builder /app/project/migrations ./migrations


ENTRYPOINT ["./app-project"]
