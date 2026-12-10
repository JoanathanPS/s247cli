---
description: Monitor groups, subgroups and the business view tree.
---

# Groups and business view

## Scope

How monitors are grouped and the status of a whole group.
Coverage groups: Monitor Groups, Subgroups, Business View. Read-only.

## Commands

```sh
s247cli monitors groups list [--subgroups]
s247cli monitors groups get <group_id>
s247cli monitors groups view <group_id>     # tree with status
s247cli status --group <group_id>
s247cli reports sla summary <group_id>
```

## Key concepts

- `s247cli explain monitor_group`, `s247cli explain subgroup`, `s247cli explain group_status`.
- A group's status is derived from its members and subgroups.
- `monitor_in_group` and `group_has_subgroups` are the relations; `s247cli explain monitor_in_group`.

## Pitfalls

- Use group IDs from `groups list`, not names.
- `investigate` lists group members as `dependencies.peers`; they are not all related.
- Large trees: filter by group rather than raising `--limit`.

## API-only or blocked

Subgroup endpoints beyond `--subgroups`: `s247cli api <path>`. Creating, editing or deleting groups
is not available.
