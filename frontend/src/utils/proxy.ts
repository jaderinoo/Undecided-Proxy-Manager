import type { Container, Proxy } from '../types/api';

export function publicProxyUrl(proxy: Pick<Proxy, 'domain' | 'ssl_enabled'>): string {
  const scheme = proxy.ssl_enabled ? 'https' : 'http';
  return `${scheme}://${proxy.domain}`;
}

// Prefer the host already used by existing proxy targets. Nginx reaches
// published container ports on that host, not on the browser's loopback.
export function backendHostFromProxies(proxies: Pick<Proxy, 'target_url'>[]): string {
  const counts = new Map<string, number>();
  for (const proxy of proxies) {
    try {
      const host = new URL(proxy.target_url).hostname;
      if (!host || host === 'localhost' || host === '127.0.0.1') continue;
      counts.set(host, (counts.get(host) ?? 0) + 1);
    } catch {
      // Skip targets that are not absolute URLs.
    }
  }

  let best = '';
  let bestCount = 0;
  for (const [host, count] of counts) {
    if (count > bestCount) {
      best = host;
      bestCount = count;
    }
  }
  if (best) return best;

  const pageHost = window.location.hostname;
  if (pageHost && pageHost !== 'localhost' && pageHost !== '127.0.0.1') {
    return pageHost;
  }
  return '127.0.0.1';
}

// Most common parent domain among existing proxies, such as example.com
// from app.example.com. Used so a new site is not stuck on a placeholder.
export function parentDomainFromProxies(proxies: Pick<Proxy, 'domain'>[]): string {
  const counts = new Map<string, number>();
  for (const proxy of proxies) {
    const labels = proxy.domain.split('.').filter(Boolean);
    if (labels.length < 2) continue;
    const parent = labels.slice(-2).join('.');
    counts.set(parent, (counts.get(parent) ?? 0) + 1);
  }

  let best = '';
  let bestCount = 0;
  for (const [parent, count] of counts) {
    if (count > bestCount) {
      best = parent;
      bestCount = count;
    }
  }
  return best || 'example.com';
}

export function containerDomain(
  container: { name?: string },
  proxies: Pick<Proxy, 'domain'>[] = []
): string {
  const slug = (container.name || 'container')
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, '-')
    .replace(/-+/g, '-')
    .replace(/^-|-$/g, '')
    .replace(/-\d+$/, '') || 'container';
  return `${slug}.${parentDomainFromProxies(proxies)}`;
}

export function containerTargetUrl(
  container: Container,
  proxies: Pick<Proxy, 'target_url'>[] = []
): string {
  const host = backendHostFromProxies(proxies);
  const webPorts = [80, 3000, 5000, 8000, 8080, 9000];

  for (const port of webPorts) {
    const mapping = container.ports?.find(p => p.private_port === port && p.public_port);
    if (mapping) return `http://${host}:${mapping.public_port}`;
  }

  const first = container.ports?.find(p => p.public_port);
  if (first) return `http://${host}:${first.public_port}`;
  return `http://${host}:3000`;
}
