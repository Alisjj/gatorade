# Gator - RSS Feed Aggregator CLI

A command-line RSS feed aggregator written in Go. Manage users, follow RSS feeds, and browse posts — all from your terminal.

## Prerequisites

- [Go](https://go.dev/dl/) 1.24.3 or later
- [PostgreSQL](https://www.postgresql.org/download/) running locally or remotely

## Installation

```bash
go install github.com/alisjj/gator-go@latest
```

Make sure `$GOPATH/bin` is in your `PATH`.

## Configuration

Create `~/.gatorconfig.json` with your database connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

## Usage

First, set up the database by running the SQL schema files in `sql/schema/` against your Postgres database.

Then use the CLI:

| Command | Description |
|---------|-------------|
| `gator register <name>` | Create a new user |
| `gator login <name>` | Log in as a user |
| `gator users` | List all users |
| `gator addfeed <name> <url>` | Add a new RSS feed |
| `gator feeds` | List all feeds |
| `gator follow <url>` | Follow a feed |
| `gator following` | Show followed feeds |
| `gator unfollow <url>` | Unfollow a feed |
| `gator agg <duration>` | Start aggregating posts (e.g. `60s`) |
| `gator browse [limit]` | Browse recent posts |
| `gator reset` | Reset all data |
