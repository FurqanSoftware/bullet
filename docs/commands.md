# Commands

## setup

Prepare servers for application deployment. Installs Docker and creates the application directory structure.

```sh
bullet -H 192.168.0.3 setup
bullet -H 192.168.0.3 setup --environ env.production
```

| Flag        | Description                                        |
|-------------|----------------------------------------------------|
| `--environ` | Path to an environment file to push during setup.  |

What it does:

1. Installs Docker (skipped if already installed).
2. Creates `/opt/<identifier>/releases/` directory.
3. Creates an empty `/opt/<identifier>/env` file.
4. Optionally uploads the environment file. If it has changed, running containers are restarted (see [environ:push](#environpush)).
5. Prints a summary table showing what happened on each node.

## deploy

Package and deploy the application to servers.

```sh
bullet -H 192.168.0.3 deploy app.tar.gz
bullet -H 192.168.0.3 deploy app.tar.gz --environ env.production
bullet -H 192.168.0.3 deploy app.tar.gz --setup --scale
bullet -H 192.168.0.3 deploy app.tar.gz --setup --environ env.production --scale
```

The argument is a path to a tarball containing your application files.

| Flag        | Description                                                        |
|-------------|--------------------------------------------------------------------|
| `--environ` | Path to an environment file to push before deploying.              |
| `--setup`   | Run server setup (install Docker, create directories) before deploying. |
| `--scale`   | Auto scale programs using Bulletspec rules after deploying.        |
| `--skip-hooks` | Do not run [post-deploy hooks](bulletspec.md#hooks).            |

What it does:

1. Computes the SHA256 hash of the tarball.
2. For each selected node:
   - Optionally runs server setup (if `--setup` is set).
   - Optionally uploads the environment file (if `--environ` is set), unless it is unchanged.
   - Checks if this release is already deployed (by comparing hashes). Skips if so. If the environment file has changed, running containers are still restarted.
   - Uploads the tarball to `/tmp/` on the server.
   - Extracts it to `/opt/<identifier>/releases/<timestamp>-<hash>/`.
   - Removes the temporary tarball.
   - Updates `/opt/<identifier>/current` (via symlink or copy, based on `deploy.current`).
   - Builds Docker images for programs that have a `dockerfile` defined.
   - Reloads running containers using the configured [reload method](bulletspec.md#reload). Containers are restarted instead if their image was rebuilt or the environment file has changed.
   - Writes the hash to `/opt/<identifier>/current.hash`.
   - Prunes old releases, keeping the 5 most recent.
   - Optionally scales programs using the Bulletspec scaling rules (if `--scale` is set).
3. Prints a summary table showing what happened on each node.
4. Runs [post-deploy hooks](bulletspec.md#hooks), unless every node was skipped or `--skip-hooks` is set.

## status

Print the status of all application containers across nodes.

```sh
bullet -H 192.168.0.3 status
```

Outputs a table showing how many instances of each program are running and healthy on each node, with totals.

## restart

Restart application containers on selected nodes.

```sh
# Restart everything
bullet -H 192.168.0.3 restart

# Restart all web instances
bullet -H 192.168.0.3 restart web

# Restart only web instance 2
bullet -H 192.168.0.3 restart web:2

# Mix programs and specific instances
bullet -H 192.168.0.3 restart web:2 worker deferred:1 deferred:2
```

With no arguments, restarts every container of every program. Each argument filters which containers to restart: a bare program key (`web`) restarts every instance of that program; `key:N` restarts only instance N. Filters are additive.

Stops and recreates each matching container. When every container is restarted, the environment file on the server is recorded as applied in `/opt/<identifier>/env.hash`.

## run

Run a program as a one-off interactive container.

```sh
bullet -H 192.168.0.3 run web
```

The argument is a program key from the Bulletspec. The container is removed after it exits. This is useful for running management commands, debugging, or one-off tasks.

By default the container runs the program's `command`. To run something else in the same image, with the same environment file, volumes and user, put the command after `--`:

```sh
bullet -H 192.168.0.3 run shell -- ./ctl migrate --dry-run
```

The command is run directly, not through a shell inside the container. Each argument is passed as is, so use `sh -c '...'` for pipes, redirection or variable expansion inside the container.

When stdin and stdout are both terminals, the container gets a pseudo-terminal, for interactive use. Otherwise it runs without one: stdin, stdout and stderr are streamed separately and unchanged, so input and output can be redirected:

```sh
bullet -c production --select=worker-1 run shell -- ./ctl action --dry-run < tags.jsonl > report.jsonl
```

The command's stdin is closed when the input ends. Bullet's own messages go to stderr, and the node prompt, if any, is shown on the terminal, so neither ends up in the output.

If the command exits with a non-zero status, `bullet run` exits with the same status, so scripts can check it. The container is removed either way.

Without a pseudo-terminal, Ctrl-C (or SIGTERM) sends SIGINT to the command and waits up to 5 seconds for it to exit, still passing its output through. The container is then stopped and removed, and `bullet run` exits with status 130. Press Ctrl-C again to exit immediately.

## hook:run

Run one or more post-deploy hooks without deploying.

```sh
bullet -H 192.168.0.3 hook:run makeindexes
bullet -H 192.168.0.3 hook:run makeindexes purgecache
```

Each hook runs once on the first selected node, or on every selected node if its `nodes` field is `all`. Hooks run in the order given. If a hook fails, the remaining hooks are not run.

## scale

Scale program instances on selected nodes.

```sh
# Scale to specific counts
bullet -H 192.168.0.3 scale web=4 worker=2

# Use default scaling rules from Bulletspec
bullet -H 192.168.0.3 scale
```

When called with arguments, each argument is in `program=count` format.

When called without arguments, Bullet evaluates the [scaling rules](bulletspec.md#scaling-rules) defined in the Bulletspec against each node's properties (tags, hardware) to determine the desired instance counts.

Bullet reports how many containers were created or removed and prints a summary table showing the desired count and change for each program on each node.

## cron:enable

Enable one or more cron jobs on selected nodes.

```sh
bullet -H 192.168.0.3 cron:enable cleanup
bullet -H 192.168.0.3 cron:enable cleanup report
```

Creates systemd timer and service units for each job and enables them. The timer triggers a Docker container that runs the job's command.

If the job has a `healthcheck.url`, the service pings `{url}/start` before the job and `{url}/{exit_status}` after.

If the job has a `jitter`, the timer uses `RandomizedDelaySec` with `FixedRandomDelay` to spread execution.

## cron:disable

Disable one or more cron jobs on selected nodes.

```sh
bullet -H 192.168.0.3 cron:disable cleanup
```

Stops the systemd timer, removes the timer and service unit files, and reloads the systemd daemon.

## cron:status

Print the status of all cron jobs.

```sh
bullet -H 192.168.0.3 cron:status
```

Prints a table with a row for each job on each node, showing whether the job's timer is active or disabled, the next run, and the last run with its result. Times are in your local time zone.

## cron:run

Run one or more cron jobs immediately on a single node, without affecting their schedules.

```sh
# Run a job and wait for it to finish
bullet -H 192.168.0.3 cron:run cleanup

# Start jobs and return
bullet -H 192.168.0.3 cron:run cleanup report --no-wait
```

Starts the systemd service that [`cron:enable`](#cronenable) created, so the job runs exactly as it does on schedule, including health check pings. The job must be enabled on the node and not already running.

Jobs run one after another. The command waits for each to finish and exits with an error at the first that fails. With `--no-wait`, it starts all the jobs and returns. Interrupting the command doesn't stop a job that has started. Use [`cron:log`](#cronlog) to see a job's output.

## cron:log

Tail cron job output from the systemd journal.

```sh
# Tail one job
bullet -H 192.168.0.3 cron:log cleanup

# Tail all jobs, interleaved
bullet -H 192.168.0.3 cron:log

# Print everything from the last day and exit
bullet -H 192.168.0.3 cron:log cleanup --since 24h --lines all --no-follow
```

Each job runs as a systemd service, so its output (including health check pings) is kept in the journal. When more than one job is shown, or with `--timestamps`, each line is prefixed with its timestamp and unit name.

Accepts the same flags as [`log`](#log).

## environ:push

Upload an environment file to selected nodes.

```sh
bullet -H 192.168.0.3 environ:push env.production
bullet -H 192.168.0.3 environ:push env.production --no-restart
bullet -H 192.168.0.3 environ:push env.production --force
```

| Flag           | Description                                                     |
|----------------|-----------------------------------------------------------------|
| `--no-restart` | Upload the file without restarting running containers.          |
| `--force`      | Upload the file and restart containers even if it is unchanged. |

The file is uploaded to `/opt/<identifier>/env` on the server. All containers and cron jobs use this file for environment variables via Docker's `--env-file` flag.

Containers only read the environment file when they are created. So when the file has changed, all running containers are restarted to pick up the new environment. Cron jobs read it on every run and need no restart.

Bullet stores the SHA256 hash of the environment file that containers were last restarted with in `/opt/<identifier>/env.hash`. If the local file matches it, nothing is uploaded or restarted. The hash is written only after all restarts succeed, so a failed push is retried on the next run. With `--no-restart`, the hash is not updated, so the change is applied by the next `environ:push`, `deploy --environ`, or `restart`.

With `--force`, the hash check is skipped: the file is uploaded and containers are restarted even if the local file matches the recorded hash. Use it when the file on the server was edited or removed by hand.

## log

Tail container logs for a program.

```sh
# Tail instance 1 (default)
bullet -H 192.168.0.3 log web

# Tail instance 3
bullet -H 192.168.0.3 log web:3
```

Shows the last 10 lines, then streams new log output until interrupted.

| Flag | Description |
|------|-------------|
| `-n`, `--lines` | Number of lines to show from the end, or `all` (default `10`) |
| `-S`, `--since` | Only show entries newer than a duration (e.g. `2h`) or timestamp |
| `-N`, `--no-follow` | Print logs and exit instead of following |
| `-t`, `--timestamps` | Show timestamps |

## forward

Forward a port from a remote server to your local machine.

```sh
# Forward local port 8080 to remote port 8080
bullet -H 192.168.0.3 forward 8080

# Forward local port 3000 to remote port 8080
bullet -H 192.168.0.3 forward 3000:8080
```

The forwarding stays active until interrupted. Multiple connections are supported concurrently.

## prune

Remove old releases to free disk space.

```sh
bullet -H 192.168.0.3 prune
```

Keeps the 5 most recent releases in `/opt/<identifier>/releases/` and deletes the rest. This is also run automatically at the end of each deploy.

## host:shell

Open an interactive shell on a remote server.

```sh
bullet -H 192.168.0.3 host:shell
```

Starts a bash session over SSH with full PTY support.

## host:df

Show disk space usage on a remote server.

```sh
bullet -H 192.168.0.3 host:df
bullet -H 192.168.0.3 host:df --watch
bullet -H 192.168.0.3 host:df --arguments "-h"
```

| Flag          | Short | Description                             |
|---------------|-------|-----------------------------------------|
| `--watch`     | `-w`  | Continuously update output with `watch`.|
| `--arguments` | `-a`  | Additional arguments to pass to `df`.   |

## host:top

Show running processes on a remote server.

```sh
bullet -H 192.168.0.3 host:top
```

Runs `top` interactively with full PTY support.

## host:htop

Show running processes on a remote server using `htop`.

```sh
bullet -H 192.168.0.3 host:htop
```

Runs `htop` interactively with full PTY support. Requires `htop` to be installed on the host (`apt install htop`).

## sentinel:install

Install the Bullet Sentinel daemon on selected nodes.

```sh
bullet -H 192.168.0.3 sentinel:install
```

Pushes the embedded `bullet-sentinel` binary to `/usr/local/bin/`, writes the
systemd unit, and enables and starts the service. See [Sentinel](sentinel.md)
for the configuration file, exported metrics, and other operational details.
