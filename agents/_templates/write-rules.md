# Write rules (paste into any guide that has write commands)

1. Run the command without `--yes`. It sends nothing, prints `diff`, `notes` and `plan_hash`, exit 6.
2. Show the `diff` and get approval for that plan in the conversation.
3. Re-run with `--yes --expect <plan_hash>`. Exit 6 `plan_changed`: show the new plan and ask again.
4. Needs `s247cli auth login --write`. Exit 3 `write_login_required` or `missing_write_scope`: ask the user.
5. At most 5 changes per apply. The result is read back; exit 1 `verify_failed` means a mismatch.
