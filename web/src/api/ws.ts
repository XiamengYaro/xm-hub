import type { DockerSnapshot, HostMeta, HostMetrics, ProbeResult, WSMessage } from '../types/api';

export interface HostStatusPayload {
  host_id: string;
  status: 'online' | 'offline';
  last_seen_at: number;
  docker_enabled: boolean;
  docker_readonly: boolean;
  meta?: HostMeta;
}

export interface WSEventHandlers {
  onHostStatus: (ev: HostStatusPayload) => void;
  onHostMetrics: (m: HostMetrics) => void;
  onHostContainers: (snap: DockerSnapshot) => void;
  onServiceProbe: (p: ProbeResult) => void;
  onReconnect?: () => void;
}

export function connectRealtimeWS(handlers: WSEventHandlers): () => void {
  let ws: WebSocket | null = null;
  let closed = false;
  let backoff = 1000;
  let timer: number | null = null;
  let connectedOnce = false;

  const connect = () => {
    if (closed) return;
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const url = `${proto}//${window.location.host}/api/ws`;
    ws = new WebSocket(url);

    ws.onopen = () => {
      backoff = 1000;
      if (connectedOnce && handlers.onReconnect) {
        handlers.onReconnect();
      }
      connectedOnce = true;
    };

    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data) as WSMessage;
        switch (msg.type) {
          case 'host.status':
            handlers.onHostStatus(msg.payload as HostStatusPayload);
            break;
          case 'host.metrics':
            handlers.onHostMetrics(msg.payload as HostMetrics);
            break;
          case 'host.containers':
            handlers.onHostContainers(msg.payload as DockerSnapshot);
            break;
          case 'service.probe':
            handlers.onServiceProbe(msg.payload as ProbeResult);
            break;
        }
      } catch {
        // Ignore malformed frame
      }
    };

    ws.onclose = () => {
      if (closed) return;
      timer = window.setTimeout(connect, backoff);
      backoff = Math.min(backoff * 2, 15000);
    };

    ws.onerror = () => {
      ws?.close();
    };
  };

  connect();

  return () => {
    closed = true;
    if (timer !== null) {
      window.clearTimeout(timer);
    }
    ws?.close();
  };
}
