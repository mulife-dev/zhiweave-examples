// 零依赖 OAuth2 PKCE (S256) + nonce 浏览器 SSO 客户端示例（兼容严格 zero-inline CSP）
const TOKEN_KEY = 'app.oauth.accessToken';
const TX_KEY = 'app.oauth.pkceTx';

function detectEmbedded(tx) {
  return (
    Boolean(tx?.embedded) ||
    new URLSearchParams(window.location.search).get('embedded') === '1' ||
    window.self !== window.top
  );
}

function b64url(bytes) {
  let bin = '';
  bytes.forEach((b) => { bin += String.fromCharCode(b); });
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function rand(len = 32) {
  const buf = new Uint8Array(len);
  crypto.getRandomValues(buf);
  return b64url(buf);
}

async function s256(text) {
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  return b64url(new Uint8Array(hash));
}

function readSession(key) {
  try { return window.sessionStorage.getItem(key) || ''; } catch { return ''; }
}

function writeSession(key, value) {
  try {
    if (value) window.sessionStorage.setItem(key, value);
    else window.sessionStorage.removeItem(key);
  } catch { /* 隐私模式降级为内存态 */ }
}

export async function startAuthorize(caps, prompt = 'none') {
  const verifier = rand(48);
  const challenge = await s256(verifier);
  const state = rand(24);
  const nonce = rand(24);
  const redirectUri = `${window.location.origin}${window.location.pathname}`;
  const embedded = detectEmbedded();
  writeSession(
    TX_KEY,
    JSON.stringify({ verifier, state, nonce, redirectUri, embedded, returnTo: window.location.pathname }),
  );

  const url = new URL(caps.oauthAuthorizePath, window.location.origin);
  url.searchParams.set('response_type', 'code');
  url.searchParams.set('client_id', caps.oauthClientId);
  if (caps.oauthClientNamespace) url.searchParams.set('client_namespace', caps.oauthClientNamespace);
  url.searchParams.set('redirect_uri', redirectUri);
  url.searchParams.set('scope', caps.oauthScopes.join(' '));
  url.searchParams.set('code_challenge', challenge);
  url.searchParams.set('code_challenge_method', 'S256');
  url.searchParams.set('state', state);
  url.searchParams.set('nonce', nonce);
  if (prompt) url.searchParams.set('prompt', prompt);
  window.location.replace(url.toString());
}

export async function exchangeCallback(caps, verifyIdTokenNonce) {
  const url = new URL(window.location.href);
  const code = url.searchParams.get('code');
  const state = url.searchParams.get('state');
  const err = url.searchParams.get('error');
  if (!code && !err) return '';

  // 立即清除地址栏敏感参数，严禁 URL 留存 code / token
  ['code', 'state', 'error', 'error_description'].forEach((k) => url.searchParams.delete(k));
  window.history.replaceState({}, document.title, url.toString());

  const rawTx = readSession(TX_KEY);
  writeSession(TX_KEY, '');
  const tx = rawTx ? JSON.parse(rawTx) : null;
  const isEmbedded = detectEmbedded(tx);
  if (err) {
    if (err === 'login_required' || err === 'interaction_required') {
      if (isEmbedded && window.parent !== window) {
        window.parent.postMessage(
          { type: 'magicplatform:auth-required', returnTo: tx?.returnTo || window.location.pathname },
          window.location.origin,
        );
        return '';
      }
      await startAuthorize(caps, '');
      return '';
    }
    throw new Error(`OAuth authorize error: ${err}`);
  }
  if (!tx || !state || tx.state !== state) throw new Error('OAuth state mismatch');

  const body = new URLSearchParams({
    grant_type: 'authorization_code',
    client_id: caps.oauthClientId,
    code,
    redirect_uri: tx.redirectUri,
    code_verifier: tx.verifier,
  });
  if (caps.oauthClientNamespace) body.set('client_namespace', caps.oauthClientNamespace);

  // 必须显式设置 credentials: 'omit'，避免携带 Cookie 触发 Bearer 校验拒绝
  const resp = await fetch(caps.oauthTokenPath, {
    method: 'POST',
    credentials: 'omit',
    cache: 'no-store',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body,
  });
  if (!resp.ok) throw new Error(`Token exchange failed: HTTP ${resp.status}`);
  const payload = await resp.json();
  if (payload.id_token && !verifyIdTokenNonce(payload.id_token, tx.nonce)) {
    throw new Error('ID token nonce mismatch');
  }
  writeSession(TOKEN_KEY, payload.access_token || '');
  return payload.access_token || '';
}

export function notifyHostReady(appKey) {
  if (window.parent !== window) {
    window.parent.postMessage({ type: 'magicplatform:ready', appKey }, window.location.origin);
  }
}

export function listenHostMessages(onContext) {
  window.addEventListener('message', (event) => {
    if (event.origin !== window.location.origin) return;
    if (!event.data || typeof event.data !== 'object') return;
    if (typeof event.data.type !== 'string' || !event.data.type.startsWith('magicplatform:')) return;
    if (event.data.type === 'magicplatform:context' && typeof onContext === 'function') {
      onContext(event.data);
    }
  });
}
