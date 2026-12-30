# Stoodio

Stoodio is a web app for managing a private music studio, in which teachers can schedule lessons, keep track of students, and handle billing. Lessons are completed and charged automatically once they're over.

## Install

There are no prebuilt downloads, so Stoodio has to be built from source. Follow the steps under [Development](#development) to set it up, then run:

```bash
make build      # the API, as ./api
make ui-build   # the UI, in ui/dist
```

The API runs on port 8080 and doesn't serve the UI. Use a web server to serve `ui/dist` and forward `/api/*` to the API without the `/api` prefix.

**Stoodio doesn't have a login.** Anyone who can reach it can view and change everything, so only run it on a network you trust.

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

## Maintainers

- [Garon Fok](https://github.com/garonfok)

## License

Copyright (C) 2026 Garon Fok

Stoodio is licensed under the [GNU Affero General Public License 3](LICENSE).
