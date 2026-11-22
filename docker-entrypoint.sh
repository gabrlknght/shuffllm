#!/bin/sh
# Starts LLM Deckbuilder as an unprivileged user.
#
# APP_UID / APP_GID set (e.g. your own `id -u` / `id -g`): run as that user,
# so files the app touches match your account on the host.
# Not set: run as the image's built-in llm-reviewer user (10001:10001).
#
# The container starts as root only to hand /data to that user (older
# versions ran as root and left root-owned files there), then drops root
# for good before the app starts. The app itself never runs as root.
set -eu

uid="${APP_UID:-10001}"
gid="${APP_GID:-10001}"
case "$uid$gid" in *[!0-9]*) echo "APP_UID and APP_GID must be numbers" >&2; exit 1 ;; esac
if [ "$uid" = 0 ] || [ "$gid" = 0 ]; then
  echo "Refusing to run as root (APP_UID/APP_GID 0). Unset them to use the llm-reviewer user." >&2
  exit 1
fi

if [ "$(id -u)" = 0 ]; then
  # Hand over only what isn't already owned, so restarts stay quick.
  find /data \( ! -user "$uid" -o ! -group "$gid" \) -exec chown "$uid:$gid" {} +
  chmod 700 /data
  find /data -maxdepth 1 -type f -name 'models.db*' -exec chmod 600 {} +
  export HOME=/home/llm-reviewer
  exec su-exec "$uid:$gid" "$@"
fi

# Already started as a non-root user (e.g. `docker run --user`): just run.
exec "$@"
