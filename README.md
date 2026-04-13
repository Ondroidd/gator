# Gator

A CLI RSS feed aggregator built with Go and PostgreSQL. Follow your favorite feeds and browse posts right from the terminal.

## Prerequisites

- [Go](https://go.dev/dl/) (1.23 or later)
- [PostgreSQL](https://www.postgresql.org/download/) (15 or later)

## Installation

```bash
go install github.com/Ondroidd/gator@latest
```

This installs the `gator` binary to your `$GOPATH/bin` directory. Make sure that directory is in your `PATH`.

## Configuration

Create a config file at `~/.gatorconfig.json` with your database connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your PostgreSQL credentials.

Then create the database:

```bash
sudo -u postgres psql -c "CREATE DATABASE gator;"
```

Run the migrations using [Goose](https://github.com/pressly/goose):

```bash
goose -dir sql/schema postgres "your_db_url_here" up
```

## Usage

**Register a new user:**

```bash
gator register <name>
```

**Log in as an existing user:**

```bash
gator login <name>
```

**Add an RSS feed:**

```bash
gator addfeed "Boot.dev Blog" https://www.boot.dev/blog/index.xml
```

**Follow an existing feed:**

```bash
gator follow <feed_url>
```

**See feeds you're following:**

```bash
gator following
```

**Start the aggregator** (fetches new posts on a loop):

```bash
gator agg 30s
```

**Browse your posts:**

```bash
gator browse
gator browse 10
```

**Other commands:**

- `gator feeds` — list all feeds in the database
- `gator unfollow <feed_url>` — unfollow a feed
- `gator users` — list all registered users
- `gator reset` — delete all users (use with caution)