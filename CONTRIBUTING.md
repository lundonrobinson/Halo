# Contributing

Bug reports, ideas and pull requests are welcome. For a large change, open an issue first so we can agree on the approach.

## Layout

| Path | What it does |
| --- | --- |
| `cmd/halo` | The widget: windows, tray icon and menu, using the Windows API directly |
| `cmd/halo-bridge` | The status line command that Claude Code runs |
| `internal/core` | Usage data, and connecting to and disconnecting from Claude Code |
| `internal/draw` | A small software renderer and everything Halo looks like |
| `tools` | Generators for the font data, icon and images |

`internal` builds and tests on any system. The widget needs Windows.

## Before you open a pull request

```
gofmt -l .
go vet ./...
go test ./...
```

`gofmt` should print nothing. On Windows, `.\build.ps1` makes the programs and `.\tools\smoke.ps1` starts them and checks that they work. The smoke test overwrites Halo's saved readings, so quit Halo first.

Please keep to these:

- **No dependencies** outside the Go standard library.
- **No network requests**, and no reading of Claude credentials.
- **No work while idle.** Redraw only when something visible has changed.

If you change how Halo looks, run `tools/images.sh` to update the images. If you change `halo.rc`, the icon or the manifest, rebuild the resource from `cmd/halo`:

```
llvm-rc /fo halo.res halo.rc
llvm-cvtres /machine:x64 /out:rsrc_windows_amd64.syso halo.res
```

## Releasing

1. Set the new version in `cmd/halo/main_windows.go` and `cmd/halo/halo.rc`, rebuild the resource, and add a `CHANGELOG.md` entry. A test checks that they agree.
2. Merge to `main`. Then open **Actions > Release** on GitHub and choose **Run workflow**. It tests, builds, creates the tag and publishes the release. Pushing a tag such as `v1.0.1` does the same.

By contributing, you agree that your work is released under the [MIT licence](LICENSE).
