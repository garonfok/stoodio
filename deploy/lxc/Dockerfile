# Builds the two files in a release. Docker is only used to build them: the
# container runs systemd, like any other Debian container on Proxmox.
#
#   bundle    the app on its own, which containers download to update
#   template  a whole container, with the bundle installed

FROM golang:1.26-trixie AS api
ARG GOOSE_VERSION=v3.30.2
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags='-s -w' -o /out/stoodio ./cmd/api
# Leaves out the drivers for every other database
RUN GOBIN=/out go install -trimpath -ldflags='-s -w' \
    -tags='no_azuresql no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
    "github.com/pressly/goose/v3/cmd/goose@$GOOSE_VERSION"

FROM oven/bun:1 AS ui
WORKDIR /src
COPY ui/package.json ui/bun.lock ./
RUN bun install --frozen-lockfile
COPY ui ./
RUN bun run build

FROM scratch AS bundle
COPY LICENSE /
COPY --from=api /out /bin
COPY --from=ui /src/dist /ui
COPY sql/migrations /migrations
COPY deploy/lxc/files /lxc

FROM debian:trixie AS template
ARG VERSION
ENV DEBIAN_FRONTEND=noninteractive
# uuidv7() needs Postgres 18, and Debian 13 has 17
ADD https://www.postgresql.org/media/keys/ACCC4CF8.asc /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc
COPY <<EOT /etc/apt/sources.list.d/pgdg.sources
Types: deb
URIs: https://apt.postgresql.org/pub/repos/apt
Suites: trixie-pgdg
Architectures: amd64
Components: main
Signed-By: /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc
EOT
# stoodio-setup creates the database on the first boot instead, so that it
# isn't part of the template
COPY <<EOT /etc/postgresql-common/createcluster.conf
create_main_cluster = false
EOT
RUN chmod 644 /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc \
    && apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && apt-get update \
    && apt-get install -y --no-install-recommends \
        curl dbus ifupdown iproute2 isc-dhcp-client login logrotate nginx \
        passwd postgresql-18 systemd-sysv tzdata \
    && useradd --system --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin stoodio
COPY --from=bundle / /opt/stoodio/releases/$VERSION/
RUN rm /etc/nginx/sites-enabled/default \
    && "/opt/stoodio/releases/$VERSION/lxc/activate" \
    && ln -s /opt/stoodio/current/lxc/stoodio-update /usr/local/bin/stoodio-update \
    && systemctl enable nginx.service stoodio.service stoodio-update.timer
# Take out what only makes sense in Docker, and what has to be different in
# every container
RUN apt-get clean \
    && rm -rf /var/lib/apt/lists/* /usr/sbin/policy-rc.d \
        /etc/apt/apt.conf.d/docker-* /etc/dpkg/dpkg.cfg.d/docker* \
        /etc/ssl/certs/ssl-cert-snakeoil.pem /etc/ssl/private/ssl-cert-snakeoil.key \
        /var/lib/dbus/machine-id \
    && : >/etc/machine-id
