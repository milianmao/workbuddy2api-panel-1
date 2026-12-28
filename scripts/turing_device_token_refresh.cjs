#!/usr/bin/env node
'use strict';

/**
 * WorkBuddy desktop Turing Shield SDK (turing_sdk.node) device token refresher.
 *
 * Pure Node.js CommonJS script with zero external dependencies (Node 22+ recommended).
 * Supports atomic local file output (--out), authenticated remote Panel memory push
 * (PUT /panel/api/device_token and PUT /panel/api/accounts/{uid}/device_token),
 * automatic --per-account fan-out across active accounts from /panel/api/overview,
 * --legacy-post compatibility for older gateways, and optional --post-cmd hook.
 *
 * Default interval: 240s (4 minutes), default TTL: 660s (11 minutes),
 * default max token size: 65536 bytes (64KiB, matching gateway #441 / #449).
 * Never prints full tokens or API keys.
 */

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { execSync } = require('node:child_process');

const DEFAULT_MAX_TOKEN_BYTES = 65536;
const DEFAULT_CHANNEL_ID = 109144;
const DEFAULT_PRODUCT_NAME = 'WorkBuddy';
const DEFAULT_PRODUCT_VERSION = '5.13.2';
const DEFAULT_INTERVAL_SEC = 240;
const MIN_INTERVAL_SEC = 30;
const DEFAULT_TTL_SEC = 660;
const MAX_TTL_SEC = 86400;
const DEFAULT_TIMEOUT_MS = 15000;
const BACKOFF_STEPS_SEC = [15, 30, 60];

function usage() {
    console.log([
        'Usage: node scripts/turing_device_token_refresh.cjs [options]',
        '',
        'Options:',
        '  --sdk-dir <dir>         Path to native/turing-sdk (env: WORKBUDDY_TURING_SDK_DIR)',
        '  --channel-id <int>      Turing SDK channel ID (default: 109144, env: WORKBUDDY_TURING_CHANNEL_ID)',
        '  --product-name <name>   Product name (default: WorkBuddy)',
        '  --product-version <ver> Product version (default: inferred from sdk path or 5.13.2)',
        '  --out <file>            Atomically write token to local file (env: WB2A_DEVICE_TOKEN_OUT)',
        '  --push-url <url>        Panel base URL or /panel/api/device_token (env: WB2A_PUSH_URL)',
        '  --api-key <key>         Panel Bearer API key (env: WB2A_API_KEY)',
        '  --uid <uid>             Push single account token via PUT /panel/api/accounts/{uid}/device_token (env: WB2A_DEVICE_TOKEN_UID)',
        '  --per-account           Fetch /panel/api/overview and push a distinct token per eligible account (env: WB2A_PER_ACCOUNT)',
        '  --realm <cn|global|all> Account realm filter for --per-account (default: cn, env: WB2A_DEVICE_TOKEN_REALM)',
        '  --include-paused        Include paused accounts in --per-account mode',
        '  --no-global             In --per-account mode, skip pushing the global token slot',
        '  --ttl <sec>             Memory push TTL seconds, 0..86400 (default: 660, env: WB2A_DEVICE_TOKEN_TTL)',
        '  --max-bytes <n>         Max token byte length (default: 65536, env: WB2A_DEVICE_TOKEN_MAX_BYTES)',
        '  --legacy-post           Use legacy POST /panel/api/device_token with {"device_token": ...}',
        '  --post-cmd <cmd>        Shell command executed after writing --out (env: WB2A_POST_CMD)',
        '  --interval <sec>        Refresh interval in seconds (default: 240, min: 30, env: WB2A_REFRESH_INTERVAL)',
        '  --once                  Run one refresh cycle and exit',
        '  --dry-run               Fetch and validate only (usable with --once)',
        '  --no-cache              Set usingCachedMessage=false when fetching token',
        '  --help                  Show this help and exit',
    ].join('\n'));
}

function parseBoolEnv(v) {
    return /^(1|true|yes|on)$/i.test(String(v || '').trim());
}

function parseArgs(argv) {
    const opts = {
        sdkDir: process.env.WORKBUDDY_TURING_SDK_DIR || '',
        channelId: process.env.WORKBUDDY_TURING_CHANNEL_ID || String(DEFAULT_CHANNEL_ID),
        productName: DEFAULT_PRODUCT_NAME,
        productVersion: '',
        out: process.env.WB2A_DEVICE_TOKEN_OUT || '',
        pushUrl: process.env.WB2A_PUSH_URL || '',
        apiKey: process.env.WB2A_API_KEY || '',
        uid: process.env.WB2A_DEVICE_TOKEN_UID || '',
        perAccount: parseBoolEnv(process.env.WB2A_PER_ACCOUNT),
        realm: (process.env.WB2A_DEVICE_TOKEN_REALM || 'cn').trim().toLowerCase(),
        includePaused: false,
        noGlobal: false,
        ttlSec: process.env.WB2A_DEVICE_TOKEN_TTL || String(DEFAULT_TTL_SEC),
        maxBytes: process.env.WB2A_DEVICE_TOKEN_MAX_BYTES || String(DEFAULT_MAX_TOKEN_BYTES),
        legacyPost: false,
        postCmd: process.env.WB2A_POST_CMD || '',
        intervalSec: process.env.WB2A_REFRESH_INTERVAL || String(DEFAULT_INTERVAL_SEC),
        once: false,
        dryRun: false,
        noCache: false,
        help: false,
    };
    const needValue = (i, flag) => {
        if (i + 1 >= argv.length) {
            throw new Error(`Missing value for ${flag}`);
        }
        return argv[i + 1];
    };
    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        switch (arg) {
            case '--sdk-dir': opts.sdkDir = needValue(i++, arg); break;
            case '--channel-id': opts.channelId = needValue(i++, arg); break;
            case '--product-name': opts.productName = needValue(i++, arg); break;
            case '--product-version': opts.productVersion = needValue(i++, arg); break;
            case '--out': opts.out = needValue(i++, arg); break;
            case '--push-url': opts.pushUrl = needValue(i++, arg); break;
            case '--api-key': opts.apiKey = needValue(i++, arg); break;
            case '--uid': opts.uid = needValue(i++, arg); break;
            case '--per-account': opts.perAccount = true; break;
            case '--realm': opts.realm = needValue(i++, arg).trim().toLowerCase(); break;
            case '--include-paused': opts.includePaused = true; break;
            case '--no-global': opts.noGlobal = true; break;
            case '--ttl': opts.ttlSec = needValue(i++, arg); break;
            case '--max-bytes': opts.maxBytes = needValue(i++, arg); break;
            case '--legacy-post': opts.legacyPost = true; break;
            case '--post-cmd': opts.postCmd = needValue(i++, arg); break;
            case '--interval': opts.intervalSec = needValue(i++, arg); break;
            case '--once': opts.once = true; break;
            case '--dry-run': opts.dryRun = true; break;
            case '--no-cache': opts.noCache = true; break;
            case '--help':
            case '-h': opts.help = true; break;
            default:
                throw new Error(`Unknown option: ${arg}`);
        }
    }
    return opts;
}

function compareSemver(a, b) {
    const pa = a.split('.').map((n) => parseInt(n, 10) || 0);
    const pb = b.split('.').map((n) => parseInt(n, 10) || 0);
    const len = Math.max(pa.length, pb.length);
    for (let i = 0; i < len; i++) {
        const da = pa[i] || 0;
        const db = pb[i] || 0;
        if (da !== db) return da - db;
    }
    return 0;
}

function detectSdkDir() {
    if (process.platform === 'darwin') {
        const macDir = '/Applications/WorkBuddy.app/Contents/Resources/app.asar.unpacked/native/turing-sdk';
        if (fs.existsSync(path.join(macDir, 'index.cjs'))) {
            return { sdkDir: macDir, version: '' };
        }
        return null;
    }
    const roots = [];
    if (process.env.LOCALAPPDATA) {
        roots.push(path.join(process.env.LOCALAPPDATA, 'Programs', 'WorkBuddy', 'versions'));
    }
    roots.push(
        'C:\\Program Files\\WorkBuddy\\versions',
        'D:\\soft\\workbuddy\\versions',
        'E:\\soft\\workbuddy\\versions',
    );
    const candidates = [];
    for (const root of roots) {
        if (!fs.existsSync(root)) continue;
        let entries;
        try {
            entries = fs.readdirSync(root, { withFileTypes: true });
        } catch {
            continue;
        }
        for (const ent of entries) {
            if (!ent.isDirectory() || !/^\d+\.\d+\.\d+/.test(ent.name)) continue;
            const sdkDir = path.join(root, ent.name, 'resources', 'app.asar.unpacked', 'native', 'turing-sdk');
            if (fs.existsSync(path.join(sdkDir, 'index.cjs')) &&
                fs.existsSync(path.join(sdkDir, 'build', 'Release', 'turing_sdk.node'))) {
                candidates.push({ sdkDir, version: ent.name });
            }
        }
    }
    if (candidates.length === 0) return null;
    candidates.sort((a, b) => compareSemver(b.version, a.version));
    return candidates[0];
}

function inferVersionFromPath(sdkDir) {
    const m = sdkDir.match(/versions[\\/](\d+\.\d+\.\d+(?:[-+.\w]*)?)[\\/]/i);
    return m ? m[1] : '';
}

function validateToken(raw, maxBytes = DEFAULT_MAX_TOKEN_BYTES) {
    if (typeof raw !== 'string') {
        throw new Error('SDK returned non-string token');
    }
    const tok = raw.trim();
    if (!tok) {
        throw new Error('SDK returned empty device token');
    }
    const byteLen = Buffer.byteLength(tok, 'utf8');
    if (byteLen > maxBytes) {
        throw new Error(`Device token exceeds ${maxBytes} bytes (got ${byteLen})`);
    }
    for (let i = 0; i < tok.length; i++) {
        const code = tok.charCodeAt(i);
        if (code < 0x21 || code > 0x7e) {
            throw new Error('Device token must be single-line visible ASCII');
        }
    }
    return tok;
}

function writeAtomic(filePath, content) {
    const abs = path.resolve(filePath);
    fs.mkdirSync(path.dirname(abs), { recursive: true });
    const tmp = `${abs}.tmp.${process.pid}.${Date.now()}`;
    try {
        fs.writeFileSync(tmp, content, { encoding: 'utf8', mode: 0o600 });
        fs.renameSync(tmp, abs);
    } catch (err) {
        try { fs.unlinkSync(tmp); } catch {}
        throw err;
    }
}

function normalizePanelBase(rawUrl) {
    let base = String(rawUrl || '').trim().replace(/\/+$/, '');
    base = base.replace(/\/panel\/api\/accounts\/[^/]+\/device_token$/i, '');
    base = base.replace(/\/panel\/api\/device_token$/i, '');
    return base.replace(/\/+$/, '');
}

function normalizePushUrl(rawUrl, uid = '') {
    const base = normalizePanelBase(rawUrl);
    if (uid) {
        return `${base}/panel/api/accounts/${encodeURIComponent(uid)}/device_token`;
    }
    return `${base}/panel/api/device_token`;
}

function authHeaders(apiKey) {
    const headers = { 'Content-Type': 'application/json' };
    if (apiKey) {
        headers.Authorization = `Bearer ${apiKey}`;
    }
    return headers;
}

async function fetchEligibleAccounts(pushUrl, apiKey, realm = 'cn', includePaused = false) {
    const target = `${normalizePanelBase(pushUrl)}/panel/api/overview`;
    const headers = {};
    if (apiKey) {
        headers.Authorization = `Bearer ${apiKey}`;
    }
    const res = await fetch(target, {
        method: 'GET',
        headers,
        signal: AbortSignal.timeout(DEFAULT_TIMEOUT_MS),
    });
    if (!res.ok) {
        const text = (await res.text().catch(() => '')).slice(0, 200);
        throw new Error(`Overview fetch failed HTTP ${res.status}: ${text}`);
    }
    const data = await res.json();
    const accounts = Array.isArray(data && data.accounts) ? data.accounts : [];
    return filterAccounts(accounts, realm, includePaused);
}

function filterAccounts(accounts, realm = 'cn', includePaused = false) {
    const wantRealm = String(realm || 'cn').trim().toLowerCase();
    const uids = [];
    for (const acc of accounts) {
        if (!acc || typeof acc.uid !== 'string' || !acc.uid.trim()) continue;
        if (acc.disabled) continue;
        if (!includePaused && acc.paused) continue;
        const accRealm = String(acc.realm || 'cn').trim().toLowerCase();
        if (wantRealm !== 'all' && accRealm !== wantRealm) continue;
        uids.push(acc.uid.trim());
    }
    return uids;
}

async function pushToken(pushUrl, apiKey, token, { uid = '', ttlSec = DEFAULT_TTL_SEC, legacyPost = false } = {}) {
    const target = normalizePushUrl(pushUrl, legacyPost ? '' : uid);
    const method = legacyPost ? 'POST' : 'PUT';
    const body = legacyPost
        ? JSON.stringify({ device_token: token })
        : JSON.stringify({ token, ttl_seconds: ttlSec });
    const res = await fetch(target, {
        method,
        headers: authHeaders(apiKey),
        body,
        signal: AbortSignal.timeout(DEFAULT_TIMEOUT_MS),
    });
    if (!res.ok) {
        const text = (await res.text().catch(() => '')).slice(0, 200);
        throw new Error(`Push ${method} failed HTTP ${res.status}: ${text}`);
    }
    return res.status;
}

async function fetchOneToken(sdk, opts) {
    const raw = await sdk.fetchDeviceToken({
        usingCachedMessage: !opts.noCache,
        includesOutdatedMessage: false,
        includesDeviceInfo: true,
        timeoutMs: DEFAULT_TIMEOUT_MS,
    });
    return validateToken(raw, opts.maxBytesNum);
}

function shortHash(tok) {
    return crypto.createHash('sha256').update(tok, 'utf8').digest('hex').slice(0, 12);
}

function logInfo(msg) {
    console.log(`[${new Date().toISOString()}] ${msg}`);
}

function logError(msg) {
    console.error(`[${new Date().toISOString()}] ERROR: ${msg}`);
}

async function runOnce(sdk, opts) {
    const t0 = Date.now();
    if (opts.perAccount) {
        if (!opts.pushUrl) {
            throw new Error('--per-account requires --push-url');
        }
        if (opts.legacyPost) {
            throw new Error('--per-account cannot be combined with --legacy-post');
        }
        const uids = await fetchEligibleAccounts(opts.pushUrl, opts.apiKey, opts.realm, opts.includePaused);
        const hashes = new Set();
        let minLen = Infinity;
        let maxLen = 0;
        let okCount = 0;
        const errors = [];

        for (const uid of uids) {
            try {
                const tok = await fetchOneToken(sdk, opts);
                const len = Buffer.byteLength(tok, 'utf8');
                hashes.add(shortHash(tok));
                if (len < minLen) minLen = len;
                if (len > maxLen) maxLen = len;
                if (!opts.dryRun) {
                    await pushToken(opts.pushUrl, opts.apiKey, tok, { uid, ttlSec: opts.ttlSecNum });
                }
                okCount += 1;
            } catch (err) {
                errors.push(`${uid.slice(0, 8)}:${err && err.message ? err.message : String(err)}`);
            }
        }

        let globalStatus = 'skipped';
        if (!opts.noGlobal) {
            const tok = await fetchOneToken(sdk, opts);
            const len = Buffer.byteLength(tok, 'utf8');
            hashes.add(shortHash(tok));
            if (len < minLen) minLen = len;
            if (len > maxLen) maxLen = len;
            if (!opts.dryRun) {
                const st = await pushToken(opts.pushUrl, opts.apiKey, tok, { ttlSec: opts.ttlSecNum });
                globalStatus = String(st);
            } else {
                globalStatus = 'dry-run';
            }
            if (opts.out && !opts.dryRun) {
                writeAtomic(opts.out, `${tok}\n`);
                if (opts.postCmd) {
                    execSync(opts.postCmd, { stdio: 'inherit' });
                }
            }
        }

        const lenRange = maxLen > 0 ? `${minLen}..${maxLen}` : '0';
        const suffix = errors.length > 0 ? ` errs=${errors.length} [${errors.slice(0, 3).join('; ')}]` : '';
        logInfo(`per-account realm=${opts.realm} pushed=${okCount}/${uids.length} unique=${hashes.size} len=${lenRange} global=${globalStatus} durationMs=${Date.now() - t0}${suffix}`);
        if (uids.length > 0 && okCount === 0) {
            throw new Error(`All ${uids.length} per-account pushes failed`);
        }
        return;
    }

    const tok = await fetchOneToken(sdk, opts);
    const byteLen = Buffer.byteLength(tok, 'utf8');
    const prefix = tok.slice(0, 4);
    const sinks = [];

    if (!opts.dryRun && opts.out) {
        writeAtomic(opts.out, `${tok}\n`);
        sinks.push(`file=${opts.out}`);
        if (opts.postCmd) {
            execSync(opts.postCmd, { stdio: 'inherit' });
            sinks.push('post-cmd=ok');
        }
    }
    if (!opts.dryRun && opts.pushUrl) {
        const status = await pushToken(opts.pushUrl, opts.apiKey, tok, {
            uid: opts.uid,
            ttlSec: opts.ttlSecNum,
            legacyPost: opts.legacyPost,
        });
        sinks.push(`${opts.legacyPost ? 'post' : 'put'}${opts.uid ? `(${opts.uid.slice(0, 8)})` : ''}=${status}`);
    }
    if (opts.dryRun) {
        sinks.push('dry-run');
    }
    logInfo(`refreshed device token prefix=${prefix}... len=${byteLen} durationMs=${Date.now() - t0} ${sinks.join(' ')}`);
}

async function main() {
    const opts = parseArgs(process.argv.slice(2));
    if (opts.help) {
        usage();
        return;
    }

    const channelId = Number.parseInt(opts.channelId, 10);
    if (!Number.isInteger(channelId) || channelId <= 0 || channelId > 2147483647) {
        throw new Error(`Invalid --channel-id: ${opts.channelId}`);
    }
    const ttlSecNum = Number.parseInt(opts.ttlSec, 10);
    if (!Number.isInteger(ttlSecNum) || ttlSecNum < 0 || ttlSecNum > MAX_TTL_SEC) {
        throw new Error(`Invalid --ttl (expected 0..${MAX_TTL_SEC}): ${opts.ttlSec}`);
    }
    const maxBytesNum = Number.parseInt(opts.maxBytes, 10);
    if (!Number.isInteger(maxBytesNum) || maxBytesNum < 1024) {
        throw new Error(`Invalid --max-bytes (expected >=1024): ${opts.maxBytes}`);
    }
    if (!['cn', 'global', 'all'].includes(opts.realm)) {
        throw new Error(`Invalid --realm (expected cn|global|all): ${opts.realm}`);
    }
    if (opts.perAccount && opts.uid) {
        throw new Error('--per-account and --uid are mutually exclusive');
    }
    if (opts.legacyPost && opts.uid) {
        throw new Error('--legacy-post cannot be combined with --uid');
    }
    opts.ttlSecNum = ttlSecNum;
    opts.maxBytesNum = maxBytesNum;

    const intervalSec = Math.max(MIN_INTERVAL_SEC, Number.parseInt(opts.intervalSec, 10) || DEFAULT_INTERVAL_SEC);

    if (!opts.out && !opts.pushUrl && !(opts.once && opts.dryRun)) {
        throw new Error('Specify at least one target (--out or --push-url), or pass --once --dry-run');
    }

    if (process.platform !== 'win32' && process.platform !== 'darwin') {
        throw new Error(`Unsupported platform ${process.platform}; turing_sdk.node requires Windows or macOS`);
    }

    let sdkDir = opts.sdkDir;
    let detectedVersion = '';
    if (!sdkDir) {
        const found = detectSdkDir();
        if (!found) {
            throw new Error('Could not auto-detect native/turing-sdk; pass --sdk-dir');
        }
        sdkDir = found.sdkDir;
        detectedVersion = found.version;
    }
    const productVersion = opts.productVersion || detectedVersion || inferVersionFromPath(sdkDir) || DEFAULT_PRODUCT_VERSION;

    // eslint-disable-next-line import/no-dynamic-require
    const sdk = require(sdkDir);
    if (!sdk.isSupported()) {
        throw new Error(`Turing SDK unavailable: ${sdk.getLoadError() || 'unsupported'}`);
    }
    if (process.platform === 'darwin') {
        sdk.configure(channelId, opts.productName, productVersion, true);
    } else {
        sdk.configure(channelId, opts.productName, productVersion);
    }
    logInfo(`loaded turing-sdk from ${sdkDir} (channel=${channelId} product=${opts.productName}/${productVersion} maxBytes=${maxBytesNum} ttl=${ttlSecNum}s)`);

    if (opts.once) {
        await runOnce(sdk, opts);
        return;
    }

    let stopping = false;
    let sleepTimer = null;
    let wakeSleep = null;
    const stop = (sig) => {
        if (stopping) return;
        stopping = true;
        logInfo(`received ${sig}, exiting`);
        if (sleepTimer) clearTimeout(sleepTimer);
        if (wakeSleep) wakeSleep();
    };
    process.on('SIGINT', () => stop('SIGINT'));
    process.on('SIGTERM', () => stop('SIGTERM'));

    const waitMs = (ms) => new Promise((resolve) => {
        wakeSleep = resolve;
        sleepTimer = setTimeout(() => {
            sleepTimer = null;
            wakeSleep = null;
            resolve();
        }, ms);
    });

    let failures = 0;
    while (!stopping) {
        let nextDelaySec = intervalSec;
        try {
            await runOnce(sdk, opts);
            failures = 0;
        } catch (err) {
            failures += 1;
            nextDelaySec = BACKOFF_STEPS_SEC[Math.min(failures - 1, BACKOFF_STEPS_SEC.length - 1)];
            logError(`${err && err.message ? err.message : String(err)}; retry in ${nextDelaySec}s`);
        }
        if (stopping) break;
        await waitMs(nextDelaySec * 1000);
    }
}

module.exports = {
    DEFAULT_MAX_TOKEN_BYTES,
    DEFAULT_TTL_SEC,
    parseArgs,
    validateToken,
    normalizePanelBase,
    normalizePushUrl,
    filterAccounts,
    fetchEligibleAccounts,
    pushToken,
    runOnce,
};

if (require.main === module) {
    main().catch((err) => {
        logError(err && err.message ? err.message : String(err));
        process.exit(1);
    });
}
