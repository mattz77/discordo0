# Discordo Voice

A Discord terminal client with voice channel support. It is a fork of [ayn2op/discordo](https://github.com/ayn2op/discordo) (GPL-3.0).

> [!WARNING]
> Logging in to Discord with a user token from a third-party client is against Discord's Terms of Service and can get your account banned. Use it at your own risk.

![Preview](.github/preview.png)

## Installation

### Windows (x64)

1. Download `discordo-windows-x64.zip` from the [releases page](https://github.com/mattz77/discordo0/releases).
2. Compare its SHA256 with the `.sha256` file of the same release.
3. Extract everything to one folder and run `discordo.exe`. The DLLs must stay next to it.

The binary is not code signed, so Windows SmartScreen may warn on first run.

### Building from source

Only Windows x64 is built and tested. macOS and Linux also need [libdave](https://github.com/discord/libdave) installed and visible to `pkg-config` as `dave`; this is not verified here.

You need Go (version in `go.mod`) and [MSYS2](https://www.msys2.org) with:

```bash
pacman -S --needed mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-pkgconf mingw-w64-ucrt-x86_64-portaudio mingw-w64-ucrt-x86_64-opus mingw-w64-ucrt-x86_64-opusfile
```

Then, in PowerShell:

```powershell
git clone https://github.com/mattz77/discordo0
cd discordo0
./scripts/setup-libdave.ps1
$dave = "$env:LOCALAPPDATA\libdave-1.1.0"
$env:PATH = "C:\msys64\ucrt64\bin;$dave\bin;$env:PATH"
$env:PKG_CONFIG_PATH = "$dave\pkgconfig;C:\msys64\ucrt64\lib\pkgconfig"
$env:CGO_ENABLED = "1"
$env:CC = "gcc"
go build -o discordo.exe .
```

### Wayland clipboard support

`wl-clipboard` is required for clipboard support.

## Usage

### Token (UI, recommended)

1. Run the `discordo` executable with no arguments.

2. Enter your token and click on the "Login" button to save it.

### Token (environment variable)

Set the value of the `DISCORDO_TOKEN` environment variable to the authentication token to log in with.

```sh
DISCORDO_TOKEN="<your token>" discordo
```

### QR (UI)

1. Run the `discordo` executable with no arguments.

2. Click on the "Login with QR" button.

3. Follow the instructions in the QR Login screen.

## Configuration

The configuration file allows you to configure and customize the behavior, keybindings, and theme of the application.

- Unix: `$XDG_CONFIG_HOME/discordo/config.toml` or `$HOME/.config/discordo/config.toml`
- Darwin: `$HOME/Library/Application Support/discordo/config.toml`
- Windows: `%AppData%/discordo/config.toml`

Discordo uses the default configuration if a configuration file is not found in the aforementioned path; however, the default configuration file is not written to the path. [The default configuration can be found here](./internal/config/config.toml).

> [!IMPORTANT]
> Automated user accounts or "self-bots" are against Discord's Terms of Service. I am not responsible for any loss caused by using "self-bots" or Discordo.

## License

Copyright (C) 2025-present ayn2op

This project is licensed under the GNU General Public License v3.0 (GPL-3.0).
See the [LICENSE](./LICENSE) file for the full license text.
