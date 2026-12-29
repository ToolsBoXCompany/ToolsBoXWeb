# syntax=docker/dockerfile:1

FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tbxm ./cmd/tbxm
RUN mkdir -p /out/opt/tbxm && printf '%s\n' \
    'TBXM_HOST=0.0.0.0' \
    'TBXM_PORT=8000' \
    'TBXM_ROOT=/var/www/tbxm' \
    'TBXM_ALLOW_DOTFILES=' \
    'TBXM_COMPRESSION=true' \
    'TBXM_MAINTENANCE=false' > /out/opt/tbxm/TBXWConfig

FROM scratch

COPY --from=build /out/tbxm /tbxm
COPY --from=build /out/opt/tbxm/TBXWConfig /opt/tbxm/TBXWConfig

ENV TBXM_CONFIG=/opt/tbxm/TBXWConfig

EXPOSE 8000

USER 65532:65532

ENTRYPOINT ["/tbxm"]
