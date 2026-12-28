# gw2cli(1) | GW2CLI User Manual

## NAME
gw2cli - A command-line interface for the Guild Wars 2 API.

## SYNOPSIS
**gw2cli** <COMMAND> [ARGUMENTS] [FLAGS]

## DESCRIPTION
**gw2cli** provides a fast, terminal-based interface to manage your Guild Wars 2 account. It uses a subcommand architecture to organize its various features, including inventory search, character listing, Trading Post management, and currency exchange.

The tool uses a local item cache to provide fast offline searching and to resolve item names to IDs.

## GLOBAL OPTIONS
**--verbose**
    Enable verbose output for debugging and detailed progress tracking.

**--help**
    Show the global help message and exit.

**version**
    Show the version information and exit.

## COMMANDS

### account
Show account summary, including fractal level, WvW rank, AP, account age, and playtime.

### search [TERM] [FLAGS]
Search your entire account inventory (Bank, Shared Inventory, and all Characters) for items.

**--type** *CATEGORY*
    Filter search results by a strict item type (e.g., "Weapon", "Armor").

**--character** *NAME*
    Filter search results to a specific character.

### list [types|characters|account]
List high-level account information.

**types**
    List all unique item types currently found in your inventories.

**characters**
    List all characters on the account with their level, profession, and total playtime.

**account**
    Show the account summary.

### wallet [TERM]
Show the account's wallet currencies and balances. Provide a name or currency ID to filter results, for example `wallet "Fine Rift"` or `wallet 78`.

### tp <subcommand> [ARGUMENTS]
Manage Trading Post (Commerce) activities.

**delivery**
    Show items and coins waiting to be picked up from the Trading Post.

**orders**
    Show current active buy and sell orders.

**history**
    Show the last 90 days of Trading Post transaction history.

**price** *NAME_OR_ID*
    Check current buy and sell offers on the Trading Post for a specific item.

### exchange [subcommand] [AMOUNT]
Check Gem/Coin exchange rates.

**gems** *AMOUNT*
    Calculate how many coins you would receive for a specific amount of gems.

**coins** *AMOUNT*
    Calculate how many gems you would receive for a specific amount of coins (in copper).

### cache <subcommand> [ARGUMENTS]
Manage the local item database.

**update**
    Fetch and update the local item database from the GW2 API. Recommended to run once a week.

**find** *TERM*
    Search for items in the local database by name without calling the API.

### achievements [subcommand] [FLAGS]
Track achievement progress and masteries.

**all**
    List all achievements started or completed on the account.
    **--status**=[completed|incomplete|any]
        Filter the list by completion status. Default is "any".

**find** *TERM*
    Search achievements by name and show progress.

**update-cache**
    Build or refresh the local achievement database.

**masteries**
    Show mastery points earned across all regions and total luck.

### daily [subcommand]
Track daily reset status and objectives.

**bosses**
    List world bosses. With an API key, completed bosses are marked.

**fractals**
    Show current daily fractal achievements.

**wizardsvault**
    Show daily Wizard's Vault objectives. Requires an API key.

### weekly
Show weekly raid and Wizard's Vault status. Requires an API key.

### recipes [subcommand] [ARGUMENTS]
List and search unlocked account recipes. Requires an API key and local item cache.

### collection [subcommand] [FILTER]
Show account collection summaries and unlocked skins, dyes, minis, mounts, outfits, novelties, or finishers. Requires an API key.

### legendary [TERM]
Display all items currently in your Legendary Armory. Requires an API key and local item cache.

### equipment list CHARACTER [--format FORMAT]
List unlocked equipment tabs with their tab number, title, and active marker.

### equipment show CHARACTER TAB [--short] [--format FORMAT]
Show a tab's gear, trinkets, weapons, and relic. The default is full slot tables. Use **--short** for a summary of stats, runes, gear skins, and weapon sets.

### build list CHARACTER [--format FORMAT]
List unlocked build tabs with their tab number, title, active marker, and build code or its reason for being unavailable.

### build show CHARACTER TAB [--details] [--format FORMAT]
Show a build tab's title and build code or its reason for being unavailable. Exported codes use the legacy format and omit weapon and skill-override arrays.

Use **--details** to add land and aquatic skills, selected trait positions and names, Ranger pets, and Revenant legends. Details are available even when the build code cannot be generated.

### template dump CHARACTER [--short] [--format FORMAT]
Export all build and equipment tabs. The overview pairs nonempty titles after trimming spaces and ignoring case. Duplicate titles are matched in tab order. Equipment details follow the overview. Use **--short** for summarized equipment.

For these commands, **--format markdown** (the default) produces Markdown suitable for Obsidian. **--format notion** produces Markdown for Notion import. The document is written to stdout. These commands require the **account**, **characters**, and **builds** API key permissions.

### completion SHELL
Generate a completion script for `bash`, `zsh`, `fish`, or `powershell`.

## SHELL COMPLETION

Put `gw2cli` on PATH. Use the command for your shell in the current session or add it to your shell startup file.

- Bash: run `gw2cli completion bash > "$HOME/.gw2cli-completion.bash"`, then `source "$HOME/.gw2cli-completion.bash"`.
- Zsh: run `autoload -Uz compinit` and `compinit`, then `source <(gw2cli completion zsh)`.
- Fish: `gw2cli completion fish | source`.
- PowerShell: `gw2cli completion powershell | Out-String | Invoke-Expression`.

With `GW2_API_KEY` set, completion can suggest character names and the selected character's tab numbers and titles. Suggestions are cached per key for 10 minutes under `~/.config/gw2cli/completion`. API requests have a two-second deadline.

## UNAUTHENTICATED COMMANDS
The following commands work without `GW2_API_KEY`: `exchange`, `tp price`, `daily bosses`, `daily fractals`, `cache update`, `cache find`, and `achievements update-cache`.

## EXAMPLES
**Search for "Legendary" items across the account:**
    gw2cli search "Legendary"

**Check the price of "Ectoplasm":**
    gw2cli tp price "Glob of Ectoplasm"

**List all characters and their playtime:**
    gw2cli list characters

**Calculate exchange for 400 gems:**
    gw2cli exchange gems 400

## FILES
**~/.config/gw2cli/items.json**
    The local item cache used for name resolution and offline search.

## ENVIRONMENT
**GW2_API_KEY**
    The API key used to authenticate with the Guild Wars 2 API. Must have 'account', 'inventories', 'characters', 'tradingpost', and 'wallet' permissions.

## AUTHOR
fara-moeeni (https://github.com/fara-moeeni/gw2cli)
