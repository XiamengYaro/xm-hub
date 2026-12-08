#!/bin/sh
set -eu

SERVER_URL=""
TOKEN=""
BINARY_PATH="./xmhub"
READONLY="false"

while [ $# -gt 0 ]; do
  case "$1" in
    --server)
      SERVER_URL="$2"
      shift 2
      ;;
    --token)
      TOKEN="$2"
      shift 2
      ;;
    --binary)
      BINARY_PATH="$2"
      shift 2
      ;;
    --readonly)
      READONLY="true"
      shift 1
      ;;
    *)
      echo "Unknown argument: $1" >&2
      echo "Usage: $0 --server ws://192.168.1.10:8080 --token <HOST_TOKEN> [--binary ./xmhub] [--readonly]" >&2
      exit 1
      ;;
  esac
done

if [ -z "$SERVER_URL" ] || [ -z "$TOKEN" ]; then
  echo "Usage: $0 --server ws://192.168.1.10:8080 --token <HOST_TOKEN> [--binary ./xmhub] [--readonly]" >&2
  exit 1
fi

if [ ! -f "$BINARY_PATH" ]; then
  echo "xmhub binary not found at: $BINARY_PATH" >&2
  exit 1
fi

TARGET="/usr/local/bin/xmhub"
if [ "$(id -u)" -ne 0 ]; then
  echo "Installing $TARGET requires root privileges (use sudo)." >&2
  exit 1
fi

install -m 0755 "$BINARY_PATH" "$TARGET"

if [ "$READONLY" = "true" ]; then
  "$TARGET" agent install --server "$SERVER_URL" --token "$TOKEN" --readonly
else
  "$TARGET" agent install --server "$SERVER_URL" --token "$TOKEN"
fi

"$TARGET" agent start
echo "xmhub-agent installed and started successfully."
