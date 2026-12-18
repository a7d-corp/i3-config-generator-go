# i3-config-generator-go

Generates an i3 config from a YAML file and a template, mapping workspaces to the connected monitors.

## Install

```sh
make install       # binary to ~/.local/bin
make setup-config  # sample config to ~/.config/i3-config-generator/config.yaml
```

## Usage

```sh
i3-config-generator [-c config.yaml] [-o ~/.i3/config] [-l two_mon] [-t custom.tmpl]
```

| Flag | Default |
|------|---------|
| `-c`, `--config` | `~/.config/i3-config-generator/config.yaml` |
| `-o`, `--output` | `~/.i3/config` (overwritten) |
| `-l`, `--layout` | `two_mon` (any key under `layouts`) |
| `-t`, `--template` | built-in `template/i3.tmpl` |

## Monitor roles

Layouts refer to roles, not output names:

- `primary_display`: the RandR primary output (else the leftmost).
- `left_display`, `right_display`: the other outputs, left to right by screen position. A missing monitor uses `dummy_monitors[0]` / `[1]`.

Detection uses X11 RandR (`use_native: true`) or a `detection_command` that prints the primary output first, then the others left to right.

See [`config.yaml`](config.yaml) for all options.
