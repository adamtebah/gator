# Gator

CLI RSS feed aggregator backed by PostgreSQL. Register a user, add feeds, run the collector, and browse saved posts.

## Prerequisites

- **Go** (version compatible with this module; see `go.mod`)
- **PostgreSQL** running locally or reachable over the network
- **[goose](https://github.com/pressly/goose)** (recommended) to apply SQL migrations in `sql/schema/`

## Install the CLI with `go install`

From any machine with Go installed:

```bash
go install github.com/adamtebah/gator@latest
```

Ensure your shell can find the installed binary. Go places it in `$(go env GOPATH)/bin` (often `~/go/bin`). Add that directory to your `PATH` if needed:

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

Confirm:

```bash
gator
```

(You should see a usage error if no subcommand is given—that means the binary is on your `PATH`.)

## Database setup

1. Create a database (example name: `gator`):

   ```bash
   createdb gator
   ```

2. Apply migrations with goose (install goose if you have not: `go install github.com/pressly/goose/v3/cmd/goose@latest`):

   ```bash
   goose -dir sql/schema postgres "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable" up
   ```

   Replace `USER`, `PASSWORD`, host, port, and database name to match your Postgres instance.

## Configuration

Gator reads **`~/.gatorconfig.json`** (in your home directory). Create or edit it with at least a `db_url`. After you log in or register, `current_user_name` is updated automatically.

Example:

```json
{
  "db_url": "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

## Run the program

```bash
gator <command> [arguments...]
```

### Example commands

| Command | Description |
|--------|-------------|
| `gator register <name>` | Create a user and set them as the current user |
| `gator login <name>` | Switch the current user (must already exist) |
| `gator users` | List all users; marks the current user |
| `gator reset` | Delete all users (destructive; useful in development) |
| `gator addfeed <name> <url>` | Add a feed URL and follow it as the current user |
| `gator feeds` | List all feeds in the database |
| `gator follow <url>` | Follow an existing feed by URL |
| `gator unfollow <url>` | Stop following a feed |
| `gator following` | List feeds the current user follows |
| `gator agg <duration>` | Periodically fetch feeds (e.g. `gator agg 30s`); saves new posts |
| `gator browse [limit]` | Print recent posts for feeds you follow (default limit: 2) |

Commands that need a logged-in user: `addfeed`, `follow`, `unfollow`, `following`, `browse`.

## Development

Clone the repo, apply migrations, set `db_url` in `~/.gatorconfig.json`, then:

```bash
go run . register alice
go run . addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
go run . agg 1m
```

Regenerate sqlc code after changing queries or schema:

```bash
sqlc generate
```

## License

See repository owner for license terms.
