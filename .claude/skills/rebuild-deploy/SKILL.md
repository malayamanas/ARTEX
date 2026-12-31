---
name: rebuild-deploy
description: Rebuild the PurpleSpider Docker images from this checkout and redeploy the Compose stack.
argument-hint: "[--no-cache] [--wipe-db] [--timeout SECONDS]"
disable-model-invocation: true
---

Arguments from the user: `$ARGUMENTS`

## Protect stored data and credentials

Check the deletion rules below **before** starting any command. A request to rebuild, retry, or fix a failed health check never authorizes erasing data. If the intended project or volume is ambiguous, stop before any destructive action. Confirmation applies only to the named volume.

Keep raw logs private. Remove setup tokens, passwords, connection strings, authorization headers and signing keys from excerpts. If a setup command contains a literal secret, omit the command too.

1. From the repository root, run `scripts/rebuild-deploy.sh` with those arguments. Run it in the background: a build can exceed the foreground time limit.
2. All volumes are kept by default. Never add `--wipe-db` yourself.
   - If the user passed `--wipe-db` without `--yes`, name the volume it would delete, say that it permanently erases the database and replaces the session signing key, and ask for confirmation. Add `--yes` only after they confirm.
3. When it exits, report the result: container health, and the setup-token command if the script printed one. Do not print the token itself.
4. If it fails, find the cause in the output and `docker compose logs purplespider` before proposing a fix. Do not delete volumes to get past an error.
