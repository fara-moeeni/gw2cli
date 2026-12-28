# Changelog

## 2.10.0

- Added Bash, Zsh, Fish, and PowerShell completion for commands, flags, character names, and equipment and build tabs.
- Fixed inventory and achievement filters after positional arguments. Commands like `search sword --type Weapon` and `achievements all --status=incomplete` now apply their filters.
- Migrated command parsing to Cobra while preserving existing single-dash long flags as compatibility aliases.
