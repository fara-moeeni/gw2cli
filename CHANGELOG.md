# Changelog

## 2.10.0

- Fixed inventory and achievement filters after positional arguments. Commands like `search sword --type Weapon` and `achievements all --status=incomplete` now apply their filters.
- Migrated command parsing to Cobra while preserving existing single-dash long flags as compatibility aliases.
