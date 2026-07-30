#!/bin/sh
# Runs from /docker-entrypoint.d/ before nginx starts (keeping the image's
# default command intact — that is what makes the entrypoint render
# /etc/nginx/templates/*.template with envsubst; a custom `command:` that
# doesn't start with "nginx" silently skips template rendering).
#
# Background loop: reload nginx every 6h so renewed certificates are picked up.
while :; do
    sleep 6h
    nginx -s reload
done &
