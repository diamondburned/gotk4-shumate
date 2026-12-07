# gotk4-shumate

[![AI Slop Inside](https://sladge.net/badge.svg)](https://sladge.net)

Go generated bindings for [libshumate](https://gnome.pages.gitlab.gnome.org/libshumate/), providing GTK4 map widgets for [gotk4](https://github.com/diamondburned/gotk4).

[Package documentation](https://pkg.go.dev/libdb.so/gotk4-shumate/pkg/shumate)

## Usage

```go
import "libdb.so/gotk4-shumate/pkg/shumate"
```

## Regenerating Bindings

Enter the Nix development shell and run `go generate`:

```sh
nix develop -c go generate
```
