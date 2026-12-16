# amazon-cloudwatch-agent for Haiku (DeBeOS) on arm64

This fork holds the haiku/arm64 port of the Amazon CloudWatch agent, for
[DeBeOS](https://github.com/felipedbene/Haiku-Graviton) (Haiku on AWS Graviton).
Tracking issue: [Haiku-Graviton#1205](https://github.com/felipedbene/Haiku-Graviton/issues/1205).

- **Branch `haiku/<upstream tag>`**, for example `haiku/v1.300075.0`: upstream's
  release tag plus the port, one commit per concern.
- **Tags `<upstream tag>-haiku.<N>`**: what DeBeOS builds from.
- The default branch is upstream's, untouched.

## What works

| Part | State |
|---|---|
| `amazon-cloudwatch-agent`, `config-translator` | Compile for `GOOS=haiku GOARCH=arm64`, cross from Linux and natively |
| CloudWatch Logs (tail files) | Works (Haiku-Graviton#1205 evidence). Polling file watcher |
| EC2 network check at start | Logs `No available network interface` after 5 s, then goes on to IMDS: the haiku Go toolchain's `net.Interfaces()` returns an empty list (a toolchain gap, not this fork's) |
| Host metrics (cpu, mem, disk, net, procstat, ...) | **Not yet.** gopsutil has no Haiku backend. The translator drops these inputs on haiku with one `I!` line each (`translator/cmdutil/haiku_hostmetrics.go`), so they neither log errors every interval nor publish 0/0. statsd, collectd and otlp stay. If the drop leaves nothing to run (no metrics input, no logs, no traces, no OTel YAML), as with upstream's default config (`mem` and `disk` only), config-translator exits 1 with `haiku: nothing is left to run` instead of writing a config the agent would exit on |
| `run_as_user` | Only `root` or the current user |
| `ethtool`, `linux_sysctl_fs`, Windows inputs | Not on Haiku |

### Which configs get the drop

The drop applies when config-translator runs on haiku (`runtime.GOOS`), or
when it is given `-os haiku` on any OS. The second case is for translating a
DeBeOS config on Linux. The translator's context maps haiku to linux for its
rules (`config.ToValidOs`), so the check reads the `-os` flag as given
(`Context.RequestedOs`). Without `-os haiku`, a config translated on Linux keeps
its host metric inputs. `amazon-cloudwatch-agent-ctl` on DeBeOS always
translates on the box, so the drop applies there either way.

## How the port is built

Upstream does not vendor its 600+ modules, and this fork doesn't either. The
agent's own changes are ordinary commits. Fixes to third-party modules live in
`haiku/overlay/`, listed in `haiku/overlay.txt`:

| Module | Fix |
|---|---|
| `golang.org/x/sys` | `unix` for haiku: mmap, flock, setsockopt (from `syscall`), madvise/msync/mlock/isatty (libroot via `sysvicall6`) |
| `github.com/mattn/go-isatty` | `IsTerminal` via libroot `isatty(3)` |
| `github.com/edsrzf/mmap-go` | the unix backend, tagged haiku |
| `github.com/prometheus/prometheus` | flock lock file; statfs without `f_type` (replaces 2 files) |
| `gopkg.in/fsnotify.v1` | polling backend, from [felipedbene/amazon-ssm-agent](https://github.com/felipedbene/amazon-ssm-agent) |

`haiku/build.sh` copies each listed module out of the module cache at the
version `go.mod` selects, adds the files, and builds with a temporary go.mod
(`-modfile`) that replaces only those modules. The checked-in `go.mod` and
`go.sum` stay upstream's; every other module is verified against `go.sum`.

When a rebase moves one of these modules to a new version, check its overlay
files against the new version. The replacement files (prometheus `statfs*.go`)
must be regenerated from the new copies.

## Build

You need the haiku/arm64 Go toolchain: [korli/go](https://github.com/korli/go)
at `go1.26.1-haiku1` with every `graviton/go-arm64/patches/0*.patch` from
Haiku-Graviton. Cross from Linux (`./make.bash` gives a host toolchain that
targets haiku), or natively on DeBeOS (`pkgman install golang`).

```sh
haiku/build.sh OUTDIR       # OUTDIR/{amazon-cloudwatch-agent,config-translator,config-downloader,CWAGENT_VERSION}
```

## Run (by hand, logs only)

Paths are under `/boot/system/non-packaged/amazon-cloudwatch-agent`
(`internal/agentdir`), since Haiku has no `/opt`. The translator reads JSON
configs only from `--input-dir`.

```sh
D=/boot/system/non-packaged/amazon-cloudwatch-agent
mkdir -p $D/bin $D/etc/amazon-cloudwatch-agent.d $D/logs
cp OUTDIR/amazon-cloudwatch-agent OUTDIR/config-translator OUTDIR/CWAGENT_VERSION $D/bin/
cp config.json $D/etc/amazon-cloudwatch-agent.d/config.json
$D/bin/config-translator --input-dir $D/etc/amazon-cloudwatch-agent.d --mode ec2 \
  --output $D/etc/amazon-cloudwatch-agent.toml --multi-config default
$D/bin/amazon-cloudwatch-agent -config $D/etc/amazon-cloudwatch-agent.toml \
  -otelconfig $D/etc/amazon-cloudwatch-agent.yaml -envconfig $D/etc/env-config.json
```

The instance role needs `CloudWatchAgentServerPolicy` (DeBeOS's
`ssm-instance-profile` has it).
