# Stoodio

Stoodio is a web app for managing a private music studio, in which teachers can schedule lessons, keep track of students, and handle billing. Lessons are completed and charged automatically once they're over.

## Install

**Stoodio doesn't have a login.** Anyone who can reach it can view and change everything, so only run it on a network you trust.

### Proxmox

Every [release](https://github.com/garonfok/stoodio/releases) has a container template with everything Stoodio needs. Proxmox VE has to be up to date, because older versions don't support Debian 13.

In the shell of the node that should run it, download the template and create the container. Change `local-lvm` and `vmbr0` if your storage or network has a different name.

```bash
wget -O /var/lib/vz/template/cache/stoodio-lxc-amd64.tar.gz \
  https://github.com/garonfok/stoodio/releases/latest/download/stoodio-lxc-amd64.tar.gz

pct create $(pvesh get /cluster/nextid) local:vztmpl/stoodio-lxc-amd64.tar.gz \
  --hostname stoodio --unprivileged 1 --features nesting=1 \
  --memory 512 --rootfs local-lvm:4 \
  --net0 name=eth0,bridge=vmbr0,ip=dhcp \
  --onboot 1 --start 1
```

Then open `http://` followed by the container's IP address, which `lxc-info -n <container ID> -iH` shows.

The container checks for a new release every 15 minutes and installs it. It backs up the database to `/var/lib/stoodio/backups` first, and if the new release doesn't start, it goes back to the old one and its data. To control this, run `pct enter <container ID>` and then:

```bash
stoodio-update                                  # update now
journalctl -u stoodio-update                    # see past updates
systemctl disable --now stoodio-update.timer    # stop updating automatically
```

This only updates Stoodio. For Debian and PostgreSQL, run `apt update && apt upgrade`.

### From source

Follow the steps under [Development](#development) to set it up, then run:

```bash
make build      # the API, as ./api
make ui-build   # the UI, in ui/dist
```

The API runs on port 8080 and doesn't serve the UI. Use a web server to serve `ui/dist` and forward `/api/*` to the API without the `/api` prefix.

## Development

### Requirements

- [Go](https://go.dev/dl/) v1.26.2+
- [Bun](https://bun.sh)
- [PostgreSQL](https://www.postgresql.org/download/) v18+

Or use the [dev container](https://containers.dev), which includes all of these.

To set up the development environment for Stoodio, follow the steps below:

1. Clone the repo

```bash
gh repo clone garonfok/stoodio
cd stoodio
```

2. Create an empty database, and a `.env` file with how to connect to it

```bash
DATABASE_URL=

GOOSE_DRIVER=
GOOSE_DBSTRING=
GOOSE_MIGRATION_DIR=./sql/migrations
```

For the dev container, save the file as `.devcontainer/.env` instead, and add the lines below. It creates the database for you. Do this before opening the container.

```bash
POSTGRES_USER=
POSTGRES_PASSWORD=
POSTGRES_DB=
```

3. Install the tools and dependencies

```bash
make tools      # not needed in the dev container
make install
```

4. Create the tables, and optionally fill them with made-up data

```bash
make migrate
make seed       # development only: running it again empties every table
```

5. Run the API and the UI in separate terminals

```bash
make run
make ui-dev
```

Then open <http://localhost:5173>. Run `make` to see every other command.

### Releasing

Push a tag like `v1.1.0`, or create a release with a new tag on GitHub. GitHub Actions then builds the container template, checks that it starts and updates, and adds it to the release. Containers that are already running install it from there.

To check it before tagging, run `make lxc` and `make lxc-test`, which need Docker.

## Maintainers

- [Garon Fok](https://github.com/garonfok)

## License

Copyright (C) 2026 Garon Fok

Stoodio is licensed under the [GNU Affero General Public License 3](LICENSE).
