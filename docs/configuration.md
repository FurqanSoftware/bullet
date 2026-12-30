# Configuration

Bullet can be configured through configuration files, environment variables, and command-line flags. These are applied in order, with later sources overriding earlier ones:

1. Configuration file (`Bulletcfg.<name>`)
2. Environment variables (`BULLET_*`)
3. Command-line flags

## Configuration File

Configuration files are YAML files named `Bulletcfg.<name>`. Select one with the `-c` flag:

```sh
bullet -c production deploy app.tar.gz
```

This loads `Bulletcfg.production` from the current directory. It is an error if the file does not exist.

```yaml
# Bulletcfg.production
hosts: 192.168.0.3,192.168.0.4
port: 22
identity: ~/.ssh/deploy_key

vars:
  PORT: "8080"
  ENV: production
```

| Field        | Type     | Default | Description                                |
|--------------|----------|---------|--------------------------------------------|
| `hosts`      | string   |         | Target hosts. See [Hosts](#hosts).         |
| `port`       | int      | `22`    | SSH port.                                  |
| `identity`   | string   |         | Path to SSH private key.                   |
| `vars`       | map      |         | Variables for Bulletspec expansion.        |
| `sshretries` | int      | `0`     | Number of SSH connection retries.          |
| `sshtimeout` | duration | `30s`   | SSH connection timeout.                    |

## Environment Variables

All configuration fields can be set via environment variables prefixed with `BULLET_`:

| Variable            | Field        |
|---------------------|--------------|
| `BULLET_HOSTS`      | `hosts`      |
| `BULLET_PORT`       | `port`       |
| `BULLET_IDENTITY`   | `identity`   |
| `BULLET_SSH_RETRIES`| `sshretries` |
| `BULLET_SSH_TIMEOUT` | `sshtimeout` |

Example:

```sh
export BULLET_HOSTS=192.168.0.3
export BULLET_SSH_RETRIES=3
bullet deploy app.tar.gz
```

## Command-Line Flags

| Flag               | Short | Description                              |
|--------------------|-------|------------------------------------------|
| `--config <name>`  | `-c`  | Configuration name (loads `Bulletcfg.<name>`). |
| `--hosts <hosts>`  | `-H`  | Target hosts.                            |
| `--port <port>`    | `-p`  | SSH port (default: 22).                  |
| `--identity <path>`| `-i`  | Path to SSH private key.                 |
| `--select[=<nodes>]` | `-s` | Select nodes by name, number or range, or prompt if no value is given. See [Node Selection](#node-selection). |

## Hosts

The hosts field supports two formats.

### Comma-Separated Hosts

A simple list of hostnames or IPs:

```yaml
hosts: 192.168.0.3,192.168.0.4,192.168.0.5
```

Or via flag:

```sh
bullet -H 192.168.0.3,192.168.0.4 deploy app.tar.gz
```

### Node Manifest

For more complex setups, reference a YAML manifest file with `@`:

```yaml
hosts: "@nodes.yaml"
```

The manifest is a YAML array of nodes:

```yaml
# nodes.yaml
- name: web-1
  host: 192.168.0.3
  port: 22
  tags:
    - production
    - web
  hw:
    cores: 8
    memory: 16384

- name: web-2
  host: 192.168.0.4
  port: 22
  tags:
    - production
    - web
  hw:
    cores: 8
    memory: 16384

- name: worker-1
  host: 192.168.0.5
  port: 22
  tags:
    - production
    - worker
  hw:
    cores: 4
    memory: 8192
```

#### Node Fields

| Field    | Type     | Description                                          |
|----------|----------|------------------------------------------------------|
| `name`   | string   | Display name for the node.                           |
| `host`   | string   | Hostname or IP address.                              |
| `port`   | int      | SSH port.                                            |
| `tags`   | []string | Tags for filtering and scaling expressions.          |
| `hw`     | object   | Hardware info, used in scaling expressions.           |

#### Hardware Fields

| Field    | Type | Description          |
|----------|------|----------------------|
| `cores`  | int  | Number of CPU cores. |
| `memory` | int  | Memory in MB.        |

#### Filtering by Tags

Append tags after a colon to filter nodes from the manifest:

```yaml
# All nodes
hosts: "@nodes.yaml"

# Nodes tagged "production"
hosts: "@nodes.yaml:production"

# Nodes tagged both "production" AND "web"
hosts: "@nodes.yaml:production+web"

# Nodes tagged "production" OR "staging"
hosts: "@nodes.yaml:production,staging"
```

## Variables

Variables defined in the configuration file can be used in Bulletspec using Go template syntax:

```yaml
# Bulletcfg.production
vars:
  PORT: "8080"
  WORKERS: "4"
```

```yaml
# Bulletspec
application:
  programs:
    web:
      command: ./server --port {{.Vars.PORT}} --workers {{.Vars.WORKERS}}
```

## Node Selection

Commands that operate on a single node (`run`, `log`, `forward`, `cron:run`, `cron:log`, `host:shell`, `host:df`, `host:top`, `host:htop`) prompt for a node when more than one is targeted:

```
1. web-1 (192.168.0.3:22)
2. web-2 (192.168.0.4:22)
3. worker-1 (192.168.0.5:22)
? [1]
```

Enter a number to select a node. Press Enter to accept the default.

Commands that operate on multiple nodes (`deploy`, `setup`, `restart`, `scale`, `cron:enable`, `cron:disable`, `cron:status`, `environ:push`, `prune`, `status`, `sentinel:install`) run on every targeted node. Pass `--select` (or `-s`) to prompt for a subset first:

```
1. web-1 (192.168.0.3:22)
2. web-2 (192.168.0.4:22)
3. worker-1 (192.168.0.5:22)
? [1-3]
```

Prompts are shown on the terminal, not on stdin and stdout, so they work when input and output are redirected. Without a terminal (e.g. in CI), prompting fails; select nodes with a value instead.

### Selecting Without a Prompt

Give `--select` a value to select nodes up front. The `=` is required:

```sh
bullet -c production --select=web-2 run shell
bullet -c production --select=web-1,worker-1 restart
bullet -c production -s=1-2 deploy app.tar.gz
```

The value, like the answer to the multi-node prompt, is a comma-separated list of:

| Item      | Selects                                     |
|-----------|---------------------------------------------|
| `web-1`   | Nodes named `web-1` (or with that host, if they have no name) |
| `2`       | Node 2                                      |
| `1-3`     | Nodes 1 through 3                           |

For example, `1-2,worker-1` selects nodes 1 and 2 and the node named `worker-1`. Names are matched before numbers, and an item that matches no node is an error.

With shell completion installed (`bullet completion --help`), pressing Tab after `--select=` or a comma completes node names.

Single-node commands need the value to match exactly one node; otherwise they fail instead of prompting. A bare `--select` on a single-node command shows only the single-node prompt.
