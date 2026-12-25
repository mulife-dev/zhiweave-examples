const baseUrl = (process.env.ZHIWEAVE_BASE_URL || '').replace(/\/+$/, '');
const serviceKey = process.env.ZHIWEAVE_SERVICE_KEY || '';
const operation = process.env.ZHIWEAVE_OPERATION || '';
const apiKey = process.env.ZHIWEAVE_API_KEY || '';

if (!baseUrl || !serviceKey || !operation || !apiKey) {
  console.error('请设置 ZHIWEAVE_BASE_URL、ZHIWEAVE_SERVICE_KEY、ZHIWEAVE_OPERATION 和 ZHIWEAVE_API_KEY');
  process.exit(1);
}

const endpoint = `${baseUrl}/api/v1/gateway/services/${serviceKey}/${operation}`;
const response = await fetch(endpoint, {
  method: 'GET',
  headers: {
    Accept: 'application/json',
    Authorization: `ApiKey ${apiKey}`,
  },
  signal: AbortSignal.timeout(10_000),
});

const text = await response.text();
if (!response.ok) {
  console.error(`HTTP ${response.status}: ${text}`);
  process.exit(1);
}
console.log(text);
