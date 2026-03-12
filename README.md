# ziti-watchdog

A lightweight watchdog daemon for [OpenZiti](https://openziti.io/) deployments. It dials a named health service directly over the OpenZiti fabric using the embedded Go SDK, and restarts the local router if the health endpoint becomes unreachable.

## Problem

When the ziti controller crashes and restarts, routers sometimes lose persistent connectivity even after the controller recovers. This watchdog detects the failure by probing a health endpoint exposed as a ziti service, and issues a configurable restart command to recover the router automatically.

## Architecture

```
Controller node                         Router node(s)
┌────────────────────────────────┐      ┌──────────────────────────────┐
│  nginx                         │      │  ziti-watchdog               │
│  └─ location /health → 200 ok  │      │  └─ OpenZiti SDK             │
│                                │◄─────│     dials "ziti-watchdog-    │
│  OpenZiti controller           │      │     health" service          │
│  OpenZiti router (co-located)  │      │                              │
└────────────────────────────────┘      │  on failure → restart_command│
                                        └──────────────────────────────┘
```

The health endpoint is a ziti service. Each watchdog has its own enrolled ziti identity and dials the service using the embedded SDK — no tunneler required.

## Setup

### 1. Controller node — nginx health endpoint

Add the following inside your `server { }` block:

```nginx
location /health {
    access_log off;
    return 200 "ok\n";
    add_header Content-Type text/plain;
}
```

A reference copy is in [`contrib/nginx/ziti-watchdog-health.conf`](contrib/nginx/ziti-watchdog-health.conf). It is **not** included in the router packages since it only applies to the controller node.

### 2. Controller node — create the ziti service

Create a ziti service named `ziti-watchdog-health` that intercepts traffic destined for `nginx` on the controller and configure appropriate policies so each watchdog identity can dial it.

```sh
# Create the service
ziti edge create service ziti-watchdog-health \
  --role-attributes watchdog-health

# Create a bind service policy for the hosting router
ziti edge create service-policy watchdog-health-bind Bind \
  --service-roles '@ziti-watchdog-health' \
  --identity-roles '#controller-router'

# Create a dial service policy for watchdog identities
ziti edge create service-policy watchdog-health-dial Dial \
  --service-roles '@ziti-watchdog-health' \
  --identity-roles '#watchdog'
```

### 3. Router nodes — install the package

**Debian/Ubuntu:**
```sh
dpkg -i ziti-watchdog_<version>_linux_amd64.deb
```

**Fedora/RHEL:**
```sh
rpm -i ziti-watchdog_<version>_linux_amd64.rpm
```

### 4. Router nodes — enroll an identity

Create and enroll a ziti identity for each watchdog instance:

```sh
# On the controller
ziti edge create identity watchdog-router1 \
  --role-attributes watchdog \
  -o /tmp/watchdog-router1.jwt

# On the router node
ziti edge enroll --jwt /tmp/watchdog-router1.jwt \
  --out /etc/ziti-watchdog/identity.json
```

### 5. Router nodes — configure and start

```sh
# Edit the config file
cp /etc/ziti-watchdog/config.yaml.example /etc/ziti-watchdog/config.yaml
vi /etc/ziti-watchdog/config.yaml

# Enable and start
systemctl enable --now ziti-watchdog
```

## Configuration reference

| Key | Default | Description |
|---|---|---|
| `identity_file` | *(required)* | Path to enrolled OpenZiti identity JSON |
| `service_name` | *(required)* | Name of the OpenZiti health service to dial |
| `health_path` | `/health` | HTTP path to probe |
| `check_interval` | `10s` | How often to probe |
| `check_timeout` | `5s` | Per-probe HTTP timeout |
| `failure_threshold` | `3` | Consecutive failures before restarting |
| `cooldown` | `60s` | Minimum time between restarts |
| `max_restarts` | `5` | Max restart attempts (0 = unlimited) |
| `restart_command` | *(required)* | Shell command to restart the router |

See [`contrib/config.example.yaml`](contrib/config.example.yaml) for a fully annotated example.

## Building from source

```sh
go build ./cmd/ziti-watchdog
```

## Releasing

Push a version tag to trigger the GitHub Actions release workflow:

```sh
git tag v1.0.0
git push origin v1.0.0
```

GoReleaser will build `.deb` and `.rpm` packages for `linux/amd64` and `linux/arm64` and attach them to the GitHub release.

## License

BSD 2-Clause — see [LICENSE](LICENSE).
