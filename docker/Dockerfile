FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY pkg ./pkg
COPY state ./state
COPY sidecar ./sidecar
COPY apps ./apps

ARG SERVICE_PATH
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/svc "./${SERVICE_PATH}"

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/svc /svc
ENV PORT=80
EXPOSE 80
ENTRYPOINT ["/svc"]
