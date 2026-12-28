# GW2CLI - Guild Wars 2 Inventory Search Tool

A fast and modular CLI tool written in Go to inspect your Guild Wars 2 account. It searches inventory items across your **Bank**, **Shared Inventory Slots**, **Material Storage**, **Character Bags**, and **Equipped Gear**, and can also query your **Account Wallet** currencies.

## Features

- **Full Account Search**: Scans Bank, Shared Slots, Material Storage, and all Characters (Bags + Equipment).
- **Character Management**: List all characters with level, profession, and playtime details.
- **Wallet View**: Quickly view or filter account currencies and their values.
- **Fast**: Uses concurrent requests to fetch account data and parallel processing for item resolution.
- **Smart Batching**: Automatically handles API limits when resolving thousands of item IDs.
- **Flexible Filtering**: Search by Name, Item Type, ID, or Location.

## Why a CLI?

Web tools like [GW2Efficiency](https://gw2efficiency.com/) are excellent for visual overviews, but they are someone else's interface on your data. GW2CLI gives you raw, scriptable, pipeable text output, which opens up workflows that no web UI can match:

- **Pipe into grep, awk, jq**: filter and transform your account data however you want, no UI constraints
- **Feed into your own tools**: dump your inventory, achievement progress, or trading post history into notebooks, scripts, or reports for personalised farming plans, build advice, or goal tracking
- **Automate and schedule**: run it in a cron job, diff yesterday's wallet against today's, alert yourself when a trading post order fills
- **Offline and local**: your data stays on your machine, no third-party account required beyond your own GW2 API key
- **Composable**: combine GW2CLI output with other tools: spreadsheets, databases, dashboards you control
- **Build on top of it**: wrap GW2CLI in a small API server, back a Discord bot with it, or build a lightweight mobile app that queries it, hosted wherever you want and accessible from anywhere


If you want to click around a pretty UI, GW2Efficiency is great. If you want to own your data and build on top of it, GW2CLI is for you.

## Installation

### Prerequisites
- [Go 1.23+](https://go.dev/dl/)

### Build from Source (Linux/macOS)

```bash
git clone https://github.com/fara-moeeni/gw2cli.git
cd gw2cli
make build
```

### Manual (man) Pages (Linux/macOS)

You can generate and install a `man` page for `gw2cli` to access offline documentation.

**Generate the man page (requires `go-md2man`):**
```bash
# Install tool if missing
go install github.com/cpuguy83/go-md2man/v2@latest

# Generate and install (requires sudo for /usr/local/share/man/man1/)
make man
sudo make install
```

### Build from Source (Windows)

Using **PowerShell**:
```powershell
git clone https://github.com/fara-moeeni/gw2cli.git
cd gw2cli
go build -o gw2cli.exe ./cmd/gw2cli
```

If you have `make` installed (e.g., via Chocolatey or MSYS2), you can also run `make build`.

### Triggering a Release (Maintainers Only)

The GitHub Actions pipeline automatically builds and cross-compiles binaries when a new version tag is pushed:

```bash
git checkout main
git pull origin main
git tag v2.x.x
git push origin v2.x.x
```

---

## Unauthenticated Testing (No API Key Required)

The following subcommands hit public GW2 API endpoints and work without a `GW2_API_KEY`:

**Check live Gem/Coin exchange rates:**
```bash
./gw2cli exchange
./gw2cli exchange gems 400
./gw2cli exchange coins 1000000
```

**Check live Trading Post prices:**
```bash
./gw2cli tp price "Glob of Ectoplasm"
./gw2cli tp price "Mystic Coin"
```

**Check today's world boss schedule:**
```bash
./gw2cli daily bosses
```
Without an API key this lists the public boss rotation. With an API key it also marks account completions.

**Check today's fractal dailies:**
```bash
./gw2cli daily fractals
```

**Build the local item and achievement caches:**
```bash
./gw2cli cache update
./gw2cli achievements update-cache
```

**Search the local item cache by name (no API call):**
```bash
./gw2cli cache find "Ectoplasm"
./gw2cli cache find "Twilight"
```

All other subcommands require a valid API key. See [Get an API Key](#usage) below.

## Usage

### 1. Get an API Key
You need a Guild Wars 2 API Key with at least the following permissions:
- `account`
- `inventories`
- `characters`
- `wallet`
- `builds` for `equipment`, `build`, and `template`

Generate one at: [https://account.arena.net/applications](https://account.arena.net/applications)

### 2. Set Environment Variable
Export your API key as an environment variable:

**Linux/macOS (Bash/Zsh):**
```bash
export GW2_API_KEY="YOUR_API_KEY_HERE"
man gw2cli # View full documentation (if installed)
```

**Windows (PowerShell):**
```powershell
$env:GW2_API_KEY="YOUR_API_KEY_HERE"
```

**Windows (Command Prompt):**
```cmd
set GW2_API_KEY=YOUR_API_KEY_HERE
```

### 3. Examples

Below are examples for **Linux/macOS**. For **Windows**, replace `./gw2cli` with `.\gw2cli.exe` in PowerShell or `gw2cli.exe` in Command Prompt.

**Search for an inventory item across your account:**
```bash
./gw2cli search "mystic coin"
./gw2cli search sword --type Weapon
./gw2cli search --character "MyWarrior"
```

**List account information:**
```bash
./gw2cli account
./gw2cli list characters
./gw2cli list types
```

**Show or filter account wallet currencies (Gold, Gems, Karma, Fine Rift Essence, etc.):**
```bash
./gw2cli wallet
./gw2cli wallet "Fine Rift"
./gw2cli wallet 78
```

**Check Trading Post delivery, orders, and history:**
```bash
./gw2cli tp delivery
./gw2cli tp orders
./gw2cli tp history
```

**Check Trading Post price for an item:**
```bash
./gw2cli tp price "Mystic Coin"
```

**Check current Gem/Coin exchange rates:**
```bash
./gw2cli exchange
./gw2cli exchange gems 400
./gw2cli exchange coins 1000000
```

**Check Legendary Armory:**
```bash
./gw2cli legendary
./gw2cli legendary "Twilight"
```

**Build and search the local item database:**
```bash
# Build/Refresh cache
./gw2cli cache update

# Offline name-based search
./gw2cli cache find "Twilight"
```

**Search unlocked crafting recipes:**
```bash
# List all unlocked recipes
./gw2cli recipes

# Search unlocked recipes by output item name
./gw2cli recipes find "Deldrimor"

# Find unlocked recipes that use a specific ingredient
./gw2cli recipes ingredient "Ectoplasm"
```

**Check account collections:**
```bash
# Show summary of all collections
./gw2cli collection

# List all unlocked minis
./gw2cli collection minis

# Search for "Dragon" skins
./gw2cli collection skins "Dragon"

# List unlocked dyes
./gw2cli collection dyes
```

**Track daily and weekly activities:**
```bash
# Show daily summary (Bosses, Dungeons, Fractals, Wizard's Vault)
./gw2cli daily

# Show only today's fractal dailies
./gw2cli daily fractals

# Show only world boss daily reset status when authenticated,
# or the public boss list without an API key.
./gw2cli daily bosses

# Show daily Wizard's Vault objectives
./gw2cli daily wizardsvault

# Show weekly summary (Raids, Wizard's Vault weekly)
./gw2cli weekly
```
Note: Convergences rotation is not available via the API — check [https://wiki.guildwars2.com/wiki/Convergences](https://wiki.guildwars2.com/wiki/Convergences)

**Track achievements and progression:**
```bash
# Summary of all achievement categories (AP earned)
./gw2cli achievements

# List all achievements started or completed
./gw2cli achievements all --status=incomplete

# Build/Refresh achievement cache (required for 'find')
./gw2cli achievements update-cache

# Search achievements by name (uses cache)
./gw2cli achievements find "Conqueror"

# Show mastery points by region and total luck
./gw2cli achievements masteries

# Track specific progression categories
./gw2cli achievements convergences
./gw2cli achievements raids
./gw2cli achievements fractals
./gw2cli achievements strikes
./gw2cli achievements pvp
./gw2cli achievements wvw
```
Note: `achievements update-cache` must be run before `find` is available. Achievement tracking requires the **'progression'** API key permission.

---

### Character Templates

Template commands require an API key with `account`, `characters`, and `builds`. Quote character names that contain spaces. Use the tab number shown in the list to select a tab.

```bash
./gw2cli equipment list "Character Name"
./gw2cli equipment show "Character Name" 1
./gw2cli equipment show "Character Name" 1 --short
./gw2cli build list "Character Name"
./gw2cli build show "Character Name" 1
./gw2cli build show "Character Name" 1 --details
./gw2cli template dump "Character Name" --format notion > templates.md
```

All five commands accept `--format markdown` (the default, suitable for Obsidian) or `--format notion` (Markdown for Notion import). They write the document to stdout. Equipment details default to full slot tables. Add `--short` to `equipment show` or `template dump` for stat, rune, skin, and weapon summaries. The dump pairs nonempty titles after trimming spaces and ignoring case. Duplicate titles are matched in tab order.

On Windows, use PowerShell 7.4 or newer for `>` redirection so the file keeps the CLI's UTF-8 bytes.

Build links use the legacy format, which carries traits, skills, and profession data and omits the weapon and skill-override arrays. If required data such as an inactive Revenant legend's utility order is missing, the document reports which fields prevented a code from being shown.

Add `--details` to `build show` to see land and aquatic skills, selected traits in Adept, Master, and Grandmaster order, and any Ranger pets or Revenant legends. Both output formats show these details even when the build code is unavailable.

### Shell Completion

Put `gw2cli` on your PATH, then run the setup for your shell in the current session. Add the same commands to your shell's startup file to load completion automatically.

**Bash**

```bash
gw2cli completion bash > "$HOME/.gw2cli-completion.bash"
source "$HOME/.gw2cli-completion.bash"
```

**Zsh**

```zsh
autoload -Uz compinit
compinit
source <(gw2cli completion zsh)
```

**Fish**

```fish
gw2cli completion fish | source
```

**PowerShell**

```powershell
gw2cli completion powershell | Out-String | Invoke-Expression
```

Press Tab after `gw2cli build ` to see subcommands or after `gw2cli search --type ` to see item types. With `GW2_API_KEY` set, try `gw2cli search --character ` or `gw2cli build show `. After selecting a character, the `show` commands suggest tab numbers and titles from the corresponding build or equipment tabs.

Character and tab suggestions are cached per API key for 10 minutes under `~/.config/gw2cli/completion`. The cache uses a hash of the key and contains character names and tab titles. On a cache miss the API request has a two-second deadline. Static suggestions work without an API key.

## Project Structure

The project follows a modular Go structure:

```
.
├── cmd/
│   └── gw2cli/
│       └── main.go       # CLI Entry point & flag parsing
├── internal/
│   ├── inventory/        # Core business logic: search, aggregation, wallet
│   └── ui/               # Formatted output and help systems
├── pkg/
│   └── gw2api/           # Guild Wars 2 API client implementation
├── go.mod                # Go module definition
└── Makefile              # Build automation
```

## License

MIT
