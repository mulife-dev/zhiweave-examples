// 零依赖独立入口与跨域 iframe 轻量集成桥接示例（protocol: magicplatform.embed/v2）
// 兼容严格 zero-inline CSP；access_token 仅驻留 JS 内存态，严禁写入 localStorage / URL。

const PROTOCOL = 'magicplatform.embed/v2';
const POPUP_CHANNEL_PREFIX = 'magicplatform.oauth.popup:';
let memoryAccessToken = '';

export function readEntryDisplayOptions() {
  const params = new URLSearchParams(window.location.search);
  const mode = params.get('mode') === 'embed' || window.self !== window.top ? 'embed' : 'standalone';
  const rawChrome = params.get('chrome') || 'app';
  const chrome = ['app', 'minimal', 'none'].includes(rawChrome) ? rawChrome : 'app';
  const viewport = params.get('viewport') === 'mobile' ? 'mobile' : 'auto';
  const idp = params.get('idp') || '';
  return { mode, chrome, viewport, idp };
}

export function getMemoryAccessToken() {
  return memoryAccessToken;
}

export function clearMemoryAccessToken() {
  memoryAccessToken = '';
}

function resolveHostOrigin(allowedHostOrigins = []) {
  const selfOrigin = window.location.origin;
  const candidates = Array.isArray(allowedHostOrigins) ? allowedHostOrigins : [];
  if (document.referrer) {
    try {
      const refOrigin = new URL(document.referrer).origin;
      if (refOrigin === selfOrigin || candidates.includes(refOrigin)) {
        return refOrigin;
      }
    } catch {
      // ignore invalid referrer
    }
  }
  return selfOrigin;
}

function postToHost(type, payload, allowedHostOrigins = []) {
  if (window.parent === window) return;
  const targetOrigin = resolveHostOrigin(allowedHostOrigins);
  window.parent.postMessage(
    {
      protocol: PROTOCOL,
      type,
      ...payload,
    },
    targetOrigin,
  );
}

export function notifyEmbedReady({ instanceKey, entryKey = 'home', authState = 'unknown' }, allowedHostOrigins = []) {
  postToHost('magicplatform:ready', { instanceKey, entryKey, authState }, allowedHostOrigins);
}

export function notifyEmbedTitle(title, allowedHostOrigins = []) {
  postToHost('magicplatform:title', { title }, allowedHostOrigins);
}

export function notifyEmbedAuthRequired(reason = 'login_required', allowedHostOrigins = []) {
  postToHost('magicplatform:auth-required', { reason }, allowedHostOrigins);
}

export function notifyEmbedNavigate({ path, pageKey, recordId }, allowedHostOrigins = []) {
  postToHost('magicplatform:navigate', { path, pageKey, recordId }, allowedHostOrigins);
}

export function observeEmbedResize(rootElement, allowedHostOrigins = []) {
  if (typeof ResizeObserver === 'undefined' || !rootElement || window.parent === window) {
    return () => {};
  }
  const emit = () => {
    const height = Math.ceil(rootElement.getBoundingClientRect().height);
    postToHost(
      'magicplatform:resize',
      { height, scrollHeight: document.documentElement.scrollHeight },
      allowedHostOrigins,
    );
  };
  const observer = new ResizeObserver(emit);
  observer.observe(rootElement);
  emit();
  return () => observer.disconnect();
}

export function listenEmbedMessages(allowedHostOrigins, onContext) {
  const allow = new Set([window.location.origin, ...(allowedHostOrigins || [])]);
  const handler = (event) => {
    if (!allow.has(event.origin)) return;
    if (!event.data || typeof event.data !== 'object') return;
    if (typeof event.data.type !== 'string' || !event.data.type.startsWith('magicplatform:')) return;
    if (event.data.type === 'magicplatform:context' && typeof onContext === 'function') {
      onContext(event.data, event.origin);
    }
  };
  window.addEventListener('message', handler);
  return () => window.removeEventListener('message', handler);
}

function randomBase64Url(len = 32) {
  const buf = new Uint8Array(len);
  crypto.getRandomValues(buf);
  let bin = '';
  buf.forEach((b) => { bin += String.fromCharCode(b); });
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

async function sha256Base64Url(text) {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  let bin = '';
  new Uint8Array(digest).forEach((b) => { bin += String.fromCharCode(b); });
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

/**
 * 跨域 iframe First-Party Popup PKCE 登录：
 * 1) 必须由用户点击手势触发，避免浏览器拦截弹窗；
 * 2) Popup 在第一方顶层域完成 SSO 授权并回传 authorization code + state；
 * 3) iframe 严格校验 origin === self.origin 且 state 匹配后，在内存态换取 access_token。
 */
export async function startPopupAuthorize(caps, { idp = '', popupPath = '/auth-popup/' } = {}) {
  const verifier = randomBase64Url(48);
  const challenge = await sha256Base64Url(verifier);
  const state = randomBase64Url(24);
  const nonce = randomBase64Url(24);
  const redirectUri = `${window.location.origin}${popupPath}`;

  const authUrl = new URL(caps.oauthAuthorizePath, window.location.origin);
  authUrl.searchParams.set('response_type', 'code');
  authUrl.searchParams.set('client_id', caps.oauthClientId);
  if (caps.oauthClientNamespace) authUrl.searchParams.set('client_namespace', caps.oauthClientNamespace);
  authUrl.searchParams.set('redirect_uri', redirectUri);
  authUrl.searchParams.set('scope', caps.oauthScopes.join(' '));
  authUrl.searchParams.set('code_challenge', challenge);
  authUrl.searchParams.set('code_challenge_method', 'S256');
  authUrl.searchParams.set('state', state);
  authUrl.searchParams.set('nonce', nonce);
  if (idp) authUrl.searchParams.set('idp', idp);

  const popup = window.open(authUrl.toString(), 'magicplatform_sso_popup', 'width=480,height=680,noopener=no');
  if (!popup) {
    throw new Error('登录弹窗被浏览器拦截，请允许弹窗或在新窗口打开');
  }

  const channelName = `${POPUP_CHANNEL_PREFIX}${state}`;
  const channel = typeof BroadcastChannel !== 'undefined' ? new BroadcastChannel(channelName) : null;

  const code = await new Promise((resolve, reject) => {
    let settled = false;
    const finish = (fn, val) => {
      if (settled) return;
      settled = true;
      window.removeEventListener('message', onMessage);
      if (channel) channel.close();
      clearTimeout(timer);
      fn(val);
    };
    const handlePayload = (origin, data) => {
      if (origin !== window.location.origin) return;
      if (!data || data.type !== 'magicplatform:oauth-code' || data.state !== state) return;
      if (data.error) finish(reject, new Error(`Popup OAuth error: ${data.error}`));
      else if (data.code) finish(resolve, data.code);
      else finish(reject, new Error('Missing authorization code'));
    };
    const onMessage = (event) => handlePayload(event.origin, event.data);
    window.addEventListener('message', onMessage);
    if (channel) {
      channel.onmessage = (event) => handlePayload(window.location.origin, event.data);
    }
    const timer = setTimeout(() => finish(reject, new Error('登录超时，请重试')), 120000);
  });

  const body = new URLSearchParams({
    grant_type: 'authorization_code',
    client_id: caps.oauthClientId,
    code,
    redirect_uri: redirectUri,
    code_verifier: verifier,
  });
  if (caps.oauthClientNamespace) body.set('client_namespace', caps.oauthClientNamespace);

  const resp = await fetch(caps.oauthTokenPath, {
    method: 'POST',
    credentials: 'omit',
    cache: 'no-store',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body,
  });
  if (!resp.ok) {
    throw new Error(`Token exchange failed: HTTP ${resp.status}`);
  }
  const tokenPayload = await resp.json();
  memoryAccessToken = tokenPayload.access_token || '';
  return memoryAccessToken;
}

/**
 * Popup 回调页辅助函数：回传 code 与 state 后立即关闭弹窗。
 */
export function completePopupCallback() {
  const url = new URL(window.location.href);
  const code = url.searchParams.get('code') || '';
  const state = url.searchParams.get('state') || '';
  const error = url.searchParams.get('error') || '';
  ['code', 'state', 'error', 'error_description'].forEach((k) => url.searchParams.delete(k));
  window.history.replaceState({}, document.title, url.toString());

  if (!state) return;
  const payload = { type: 'magicplatform:oauth-code', state, code, error };
  if (typeof BroadcastChannel !== 'undefined') {
    const channel = new BroadcastChannel(`${POPUP_CHANNEL_PREFIX}${state}`);
    channel.postMessage(payload);
    channel.close();
  }
  if (window.opener && window.opener !== window) {
    window.opener.postMessage(payload, window.location.origin);
  }
  window.close();
}
