import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';

const rootDir = process.cwd();
const errors = [];

const FORBIDDEN_PATTERNS = [
  { label: '内部域名 local.vpc', pattern: /local\.vpc/i },
  { label: '内部子域名 mulife.vip', pattern: /(?:default|test|apm)\.mulife\.vip/i },
  { label: '本机路径 /home/', pattern: /\/home\/[a-z0-9_-]+/i },
  { label: '本机路径 /Users/', pattern: /\/Users\/[a-z0-9_-]+/i },
  { label: '内部路径 ~/codespace', pattern: /~\/codespace/i },
  { label: '内部路径 ~/dataspace', pattern: /~\/dataspace/i },
  { label: '内部测试仓引用 magicTest', pattern: /\bmagicTest\b/ },
  { label: '内部工作区标识 WS-2026', pattern: /WS-2026/ },
  { label: '内部任务标识 TSK-', pattern: /\bTSK-[A-Z0-9]+\b/ },
  { label: '内部评审标识 RCY-', pattern: /\bRCY-[A-Z0-9]+\b/ },
  { label: '敏感弱口令片段', pattern: /yuxiang/i },
];

const FORBIDDEN_SECRET_EXT_RE = /\.(pem|key|p12|pfx|jks|crt|der)$/i;
const PEM_KEY_RE = /-----BEGIN (?:RSA |EC |OPENSSH |DSA |ENCRYPTED )?PRIVATE KEY-----/;
const INTERNAL_REPO_NAME_RE =
  /\b(?:magicPlatform|magicRunner|magicBase|magicCas|magicFile|magicWebPortal|magicOrm|magicCommon|magicEngine|magicModulesRepo|magicTest|magicDataHub|magicLicense|magic-license-go)\b/;

const FORBIDDEN_MD_PATTERNS = [
  { label: '内部仓库名', pattern: INTERNAL_REPO_NAME_RE },
  { label: '内部提交哈希', pattern: /\b(?:8b7d751|3d00d2b)\b/i },
];

function walkFiles(dirPath) {
  const results = [];
  for (const entry of fs.readdirSync(dirPath, { withFileTypes: true })) {
    if (entry.name === '.git' || entry.name === '__pycache__') continue;
    const fullPath = path.join(dirPath, entry.name);
    if (entry.isSymbolicLink()) {
      errors.push(`禁止符号链接: ${path.relative(rootDir, fullPath).replace(/\\/g, '/')}`);
      continue;
    }
    if (entry.isDirectory()) {
      results.push(...walkFiles(fullPath));
    } else if (entry.isFile()) {
      results.push(fullPath);
    }
  }
  return results;
}

function sha256File(filePath) {
  return crypto.createHash('sha256').update(fs.readFileSync(filePath)).digest('hex');
}

function hasCommand(cmd) {
  try {
    execFileSync('which', [cmd], { stdio: 'ignore' });
    return true;
  } catch {
    return false;
  }
}

const allFiles = walkFiles(rootDir);
if (fs.existsSync(path.join(rootDir, 'tests'))) {
  errors.push('对外示例仓禁止包含内部 tests/ 目录');
}
if (fs.existsSync(path.join(rootDir, 'models'))) {
  errors.push('对外示例仓禁止保留旧目录 models/，请统一使用 model-apps/');
}
for (const filePath of allFiles) {
  const rel = path.relative(rootDir, filePath).replace(/\\/g, '/');
  if (path.basename(filePath) === 'AGENTS.md') {
    errors.push(`对外示例仓禁止包含 AGENTS.md: ${rel}`);
  }
  if (/^(?:model-apps|models)\/[^/]+\/design(\/|$)/.test(rel)) {
    errors.push(`对外示例仓禁止包含内部设计目录: ${rel}`);
  }
}
const modelsDir = path.join(rootDir, 'model-apps');
const modelDirs = fs
  .readdirSync(modelsDir, { withFileTypes: true })
  .filter((e) => e.isDirectory())
  .map((e) => e.name)
  .sort();

if (modelDirs.length !== 7) {
  errors.push(`model-apps/ 预期归档 7 款模型应用，实际发现 ${modelDirs.length} 款: ${modelDirs.join(', ')}`);
}

// 1 & 2. 校验每个模型的 SHA256SUMS、unpacked/checksums.json 与多文件页面契约
for (const app of modelDirs) {
  const pkgDir = path.join(modelsDir, app, 'package');
  const sumFile = path.join(pkgDir, 'SHA256SUMS');
  const zipFile = path.join(pkgDir, 'package.zip');
  if (!fs.existsSync(sumFile) || !fs.existsSync(zipFile)) {
    errors.push(`model-apps/${app}/package 缺少 package.zip 或 SHA256SUMS`);
    continue;
  }
  const lines = fs.readFileSync(sumFile, 'utf8').trim().split(/\r?\n/);
  for (const line of lines) {
    const m = line.match(/^([a-f0-9]{64})\s+\*?(.+)$/i);
    if (!m) {
      errors.push(`model-apps/${app}/package/SHA256SUMS 格式非法: ${line}`);
      continue;
    }
    const [, expectedSha, relTarget] = m;
    const targetPath = path.join(pkgDir, relTarget);
    if (!fs.existsSync(targetPath)) {
      errors.push(`model-apps/${app}/package/SHA256SUMS 目标缺失: ${relTarget}`);
      continue;
    }
    const actualSha = sha256File(targetPath);
    if (actualSha !== expectedSha.toLowerCase()) {
      errors.push(`model-apps/${app}/package/${relTarget} SHA-256 不匹配: ${actualSha} != ${expectedSha}`);
    }
  }

  const sourceChecksPath = path.join(pkgDir, 'source-checks.json');
  if (fs.existsSync(sourceChecksPath)) {
    const sc = JSON.parse(fs.readFileSync(sourceChecksPath, 'utf8'));
    if (sc.sourceSHA256 && typeof sc.sourceSHA256 === 'object') {
      for (const [relTarget, expectedSha] of Object.entries(sc.sourceSHA256)) {
        const targetPath = path.join(modelsDir, app, relTarget);
        if (!fs.existsSync(targetPath)) {
          errors.push(`model-apps/${app}/package/source-checks.json 目标缺失: ${relTarget}`);
          continue;
        }
        const actualSha = sha256File(targetPath);
        if (actualSha !== String(expectedSha).toLowerCase()) {
          errors.push(
            `model-apps/${app}/package/source-checks.json 哈希不匹配 (${relTarget}): ${actualSha} != ${expectedSha}`,
          );
        }
      }
    }
  }

  const unpackedDir = path.join(pkgDir, 'unpacked');
  const manifestPath = path.join(unpackedDir, 'package.json');
  const checksumsPath = path.join(unpackedDir, 'checksums.json');
  if (!fs.existsSync(manifestPath) || !fs.existsSync(checksumsPath)) {
    errors.push(`model-apps/${app}/package/unpacked 缺少 package.json 或 checksums.json`);
    continue;
  }
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  if (manifest.content?.pages !== 'application/pages/index.json') {
    errors.push(`model-apps/${app} package.json content.pages 须为 application/pages/index.json，实际为: ${manifest.content?.pages}`);
  } else {
    const pagesIndexPath = path.join(unpackedDir, 'application/pages/index.json');
    if (!fs.existsSync(pagesIndexPath)) {
      errors.push(`model-apps/${app} 缺少 application/pages/index.json`);
    } else {
      const pagesIndex = JSON.parse(fs.readFileSync(pagesIndexPath, 'utf8'));
      const pagesBase = path.dirname(pagesIndexPath);
      for (const bucket of ['pages', 'dataSources', 'entityViews']) {
        const list = pagesIndex[bucket];
        if (!Array.isArray(list)) {
          errors.push(`model-apps/${app} application/pages/index.json 字段 ${bucket} 须为数组`);
          continue;
        }
        for (const item of list) {
          if (!item?.path || !fs.existsSync(path.join(pagesBase, item.path))) {
            errors.push(`model-apps/${app} application/pages/index.json 引用缺失 (${bucket}): ${item?.path}`);
          }
        }
      }
    }
  }
  if (fs.existsSync(path.join(unpackedDir, 'application/pages/definition.json'))) {
    errors.push(`model-apps/${app} 仍残留旧单文件 application/pages/definition.json`);
  }

  const checksums = JSON.parse(fs.readFileSync(checksumsPath, 'utf8'));
  const entries = checksums.files || checksums;
  if (Array.isArray(entries)) {
    for (const item of entries) {
      const fPath = path.join(unpackedDir, item.path);
      if (!fs.existsSync(fPath)) {
        errors.push(`model-apps/${app} checksums.json 文件缺失: ${item.path}`);
        continue;
      }
      const stat = fs.statSync(fPath);
      if (typeof item.size === 'number' && stat.size !== item.size) {
        errors.push(`model-apps/${app} checksums.json 大小不匹配 (${item.path}): ${stat.size} != ${item.size}`);
      }
      const digest = String(item.sha256 || item.digest || '').replace(/^sha256:/, '').toLowerCase();
      if (digest) {
        const actual = sha256File(fPath);
        if (actual !== digest) {
          errors.push(`model-apps/${app} checksums.json 哈希不匹配 (${item.path}): ${actual} != ${digest}`);
        }
      }
    }
  } else if (entries && typeof entries === 'object') {
    for (const [relP, meta] of Object.entries(entries)) {
      const fPath = path.join(unpackedDir, relP);
      if (!fs.existsSync(fPath)) {
        errors.push(`model-apps/${app} checksums.json 文件缺失: ${relP}`);
        continue;
      }
      if (typeof meta === 'string') {
        const digest = meta.replace(/^sha256:/, '').toLowerCase();
        const actual = sha256File(fPath);
        if (actual !== digest) {
          errors.push(`model-apps/${app} checksums.json 哈希不匹配 (${relP}): ${actual} != ${digest}`);
        }
      } else if (meta && typeof meta === 'object') {
        const stat = fs.statSync(fPath);
        if (typeof meta.size === 'number' && stat.size !== meta.size) {
          errors.push(`model-apps/${app} checksums.json 大小不匹配 (${relP}): ${stat.size} != ${meta.size}`);
        }
        const digest = String(meta.sha256 || meta.digest || '').replace(/^sha256:/, '').toLowerCase();
        if (digest) {
          const actual = sha256File(fPath);
          if (actual !== digest) {
            errors.push(`model-apps/${app} checksums.json 哈希不匹配 (${relP}): ${actual} != ${digest}`);
          }
        }
      }
    }
  }
}

// 3. 解析全仓 JSON 文件
let jsonCount = 0;
for (const filePath of allFiles) {
  if (filePath.endsWith('.json')) {
    jsonCount++;
    try {
      JSON.parse(fs.readFileSync(filePath, 'utf8'));
    } catch (err) {
      errors.push(`JSON 解析失败: ${path.relative(rootDir, filePath)} (${err.message})`);
    }
  }
}

// 4. 校验原生应用脚手架契约
const orchPath = path.join(rootDir, 'native-apps/minimal-sso-starter/orchestration.json');
const rtPath = path.join(rootDir, 'native-apps/minimal-sso-starter/deployment/native-runtime.json');
const orch = JSON.parse(fs.readFileSync(orchPath, 'utf8'));
const rt = JSON.parse(fs.readFileSync(rtPath, 'utf8'));
if (orch.apiVersion !== 'magic.native-orchestration/v1') errors.push('orchestration.json apiVersion 错误');
if (orch.ingresses?.[0]?.target?.listenerRef !== 'http') errors.push('orchestration.json 缺少 target.listenerRef');
if (orch.ingresses?.[0]?.portal?.openMode !== 'sameTab') errors.push('orchestration.json 缺少 portal.openMode');
if ('targetComponent' in (orch.ingresses?.[0] || {})) errors.push('orchestration.json 禁止包含 targetComponent');
if (rt.apiVersion !== 'magic.native-runtime/v1') errors.push('native-runtime.json apiVersion 错误');
if (rt.dependencies?.[0]?.kind !== 'internalMtls') errors.push('native-runtime.json 缺少 internalMtls 依赖');

// 5. 代码语法与 Go 模块编译检查
const gofmtAvailable = hasCommand('gofmt');
const goAvailable = hasCommand('go');
const pyAvailable = hasCommand('python3');
const bashAvailable = hasCommand('bash');
for (const filePath of allFiles) {
  const rel = path.relative(rootDir, filePath);
  if (filePath.endsWith('.js') || filePath.endsWith('.mjs')) {
    try {
      execFileSync(process.execPath, ['--check', filePath], { stdio: 'pipe' });
    } catch (err) {
      errors.push(`JS 语法检查失败: ${rel} (${err.stderr?.toString() || err.message})`);
    }
  } else if (filePath.endsWith('.go') && gofmtAvailable) {
    try {
      execFileSync('gofmt', ['-e', filePath], { stdio: 'pipe' });
    } catch (err) {
      errors.push(`Go 语法检查失败: ${rel} (${err.stderr?.toString() || err.message})`);
    }
  } else if (filePath.endsWith('.py') && pyAvailable) {
    try {
      execFileSync(
        'python3',
        [
          '-B',
          '-c',
          'import pathlib, sys; compile(pathlib.Path(sys.argv[1]).read_bytes(), sys.argv[1], "exec")',
          filePath,
        ],
        {
          stdio: 'pipe',
          env: { ...process.env, PYTHONDONTWRITEBYTECODE: '1' },
        },
      );
    } catch (err) {
      errors.push(`Python 语法检查失败: ${rel} (${err.stderr?.toString() || err.message})`);
    }
  } else if (filePath.endsWith('.sh') && bashAvailable) {
    try {
      execFileSync('bash', ['-n', filePath], { stdio: 'pipe' });
    } catch (err) {
      errors.push(`Shell 语法检查失败: ${rel} (${err.stderr?.toString() || err.message})`);
    }
  }
}

if (!fs.existsSync(path.join(rootDir, 'go.mod'))) {
  errors.push('缺少根目录 go.mod（api-clients/go 目录运行依赖）');
} else if (goAvailable) {
  try {
    execFileSync('go', ['vet', './api-clients/go'], { stdio: 'pipe' });
    execFileSync('go', ['build', '-o', '/dev/null', './api-clients/go'], { stdio: 'pipe' });
  } catch (err) {
    errors.push(`Go 模块检查失败: ${err.stderr?.toString() || err.message}`);
  }
}

// 6. 校验 Markdown 相对链接
let linkCount = 0;
const mdLinkRe = /\]\(([^)]+)\)/g;
for (const filePath of allFiles) {
  if (!filePath.endsWith('.md')) continue;
  const rel = path.relative(rootDir, filePath);
  const text = fs.readFileSync(filePath, 'utf8');
  let m;
  mdLinkRe.lastIndex = 0;
  while ((m = mdLinkRe.exec(text)) !== null) {
    const raw = m[1].trim();
    if (/^(https?:|mailto:|#)/i.test(raw)) continue;
    const targetRel = raw.split('#')[0].split('?')[0];
    if (!targetRel) continue;
    linkCount++;
    const resolved = path.resolve(path.dirname(filePath), targetRel);
    if (!fs.existsSync(resolved)) {
      errors.push(`Markdown 断链: ${rel} -> ${raw}`);
    }
  }
}

// 7. 公开合规、私钥与敏感词扫描（覆盖全文件原始字节与非运行契约 JSON）
const scanSelf = path.join(rootDir, 'scripts/verify-examples.mjs');
const scanExts = /\.(md|sh|py|mjs|js|go|yml|yaml|json)$/i;
const metadataJsonRe =
  /^(?:model-apps\/[^/]+\/(?:definition\/(?:profile|readiness)\.json|package\/(?:source-checks|schema-preflight)\.json)|native-apps\/.+\.json)$/;
for (const filePath of allFiles) {
  if (filePath === scanSelf) continue;
  const base = path.basename(filePath);
  const rel = path.relative(rootDir, filePath).replace(/\\/g, '/');
  if (base === '.env' || base.startsWith('.env.') || FORBIDDEN_SECRET_EXT_RE.test(base)) {
    errors.push(`禁止包含环境、密钥或证书文件: ${rel}`);
  }
  if (PEM_KEY_RE.test(fs.readFileSync(filePath).toString('latin1'))) {
    errors.push(`${rel} 命中禁止项 [私钥材料]`);
  }
  if (!scanExts.test(base) && base !== 'Dockerfile') continue;
  const lines = fs.readFileSync(filePath, 'utf8').split(/\r?\n/);
  const isMd = filePath.endsWith('.md');
  const isJson = filePath.endsWith('.json');
  const isMetaJson = metadataJsonRe.test(rel);
  lines.forEach((line, idx) => {
    for (const rule of FORBIDDEN_PATTERNS) {
      if (rule.pattern.test(line)) {
        errors.push(`${rel}:${idx + 1} 命中公开仓库禁止项 [${rule.label}] -> ${line.trim()}`);
      }
    }
    if (isMd) {
      for (const rule of FORBIDDEN_MD_PATTERNS) {
        if (rule.pattern.test(line)) {
          errors.push(`${rel}:${idx + 1} 公开文档命中禁止项 [${rule.label}] -> ${line.trim()}`);
        }
      }
    }
    if (isMetaJson && INTERNAL_REPO_NAME_RE.test(line)) {
      errors.push(`${rel}:${idx + 1} 元数据 JSON 命中内部仓库名 -> ${line.trim()}`);
    }
    if (isJson && /"sourceCommits"\s*:/.test(line)) {
      errors.push(`${rel}:${idx + 1} JSON 命中内部提交字段 [sourceCommits]`);
    }
  });
}

if (errors.length > 0) {
  console.error('❌ zhiweave-examples 校验失败:');
  for (const e of errors.slice(0, 50)) console.error('  -', e);
  if (errors.length > 50) console.error(`  ... 另有 ${errors.length - 50} 项错误`);
  process.exit(1);
}

console.log(
  `✅ zhiweave-examples 校验通过（modelApps=${modelDirs.length}, json=${jsonCount}, mdLinks=${linkCount}, gofmt=${gofmtAvailable}, go=${goAvailable}, python3=${pyAvailable}, bash=${bashAvailable}）。`,
);
