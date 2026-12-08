#!/bin/sh /etc/rc.common
# OpenWrt procd init script: copy to /etc/init.d/xmhub-agent and chmod +x

USE_PROCD=1
START=95
STOP=15

PROG="/usr/bin/xmhub"
SERVER_URL="ws://192.168.1.10:8080"
AGENT_TOKEN="REPLACE_WITH_HOST_TOKEN"

start_service() {
    procd_open_instance
    procd_set_param command "$PROG" agent run --server "$SERVER_URL" --token "$AGENT_TOKEN"
    procd_set_param respawn 3600 5 5
    procd_set_param stdout 1
    procd_set_param stderr 1
    procd_close_instance
}
