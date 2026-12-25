#!/usr/bin/env node
'use strict';

/**
 * WorkBuddy desktop Turing Shield SDK (turing_sdk.node) device token refresher.
 *
 * Pure Node.js CommonJS script with zero external dependencies (Node 22+ recommended).
 * Supports atomic local file output (--out), authenticated remote Panel hot-push
 * (--push-url + --api-key / WB2A_API_KEY), and optional post-write hook (--post-cmd).
 *
 * Default interval: 240s (4 minutes), matching official desktop 5-minute refresh cycle
 * with a safety margin. Never prints full tokens or API keys.
 */

const fs = require('node:fs');
const path = require('node:path');
const { execSync } = require('node:child_process');

const MAX_TOKEN_BYTES = 4096;
const DEFAULT_CHANNEL_ID = 109144;
const DEFAULT_PRODUCT_NAME = 'WorkBuddy';
const DEFAULT_PRODUCT_VERSION = '5.13.2';
const DEFAULT_INTERVAL_SEC = 240;
const MIN_INTERVAL_SEC = 30;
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
        '  --post-cmd <cmd>        Shell command executed after writing --out (env: WB2A_POST_CMD)',
        '  --interval <sec>        Refresh interval in seconds (default: 240, min: 30, env: WB2A_REFRESH_INTERVAL)',
        '  --once                  Run one refresh cycle and exit',
        '  --dry-run               Fetch and validate only (usable with --once)',
        '  --no-cache              Set usingCachedMessage=false when fetching token',
        '  --help                  Show this help and exit',
    ].join('\n'));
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

function validateToken(raw) {
    if (typeof raw !== 'string') {
        throw new Error('SDK returned non-string token');
    }
    const tok = raw.trim();
    if (!tok) {
        throw new Error('SDK returned empty device token');
    }
    const byteLen = Buffer.byteLength(tok, 'utf8');
    if (byteLen > MAX_TOKEN_BYTES) {
        throw new Error(`Device token exceeds ${MAX_TOKEN_BYTES} bytes (got ${byteLen})`);
    }
    for (let i = 0; i < tok.length; i++) {
        const code = tok.charCodeAt(i);
        if (code < 0x20 || code === 0x7f) {
            throw new Error('Device token contains control characters');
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

function normalizePushUrl(rawUrl) {
    const trimmed = rawUrl.trim().replace(/\/+$/, '');
    if (trimmed.endsWith('/panel/api/device_token')) {
        return trimmed;
    }
    return `${trimmed}/panel/api/device_token`;
}

async function pushToken(pushUrl, apiKey, token) {
    const target = normalizePushUrl(pushUrl);
    const headers = { 'Content-Type': 'application/json' };
    if (apiKey) {
        headers.Authorization = `Bearer ${apiKey}`;
    }
    const res = await fetch(target, {
        method: 'POST',
        headers,
        body: JSON.stringify({ device_token: token }),
        signal: AbortSignal.timeout(DEFAULT_TIMEOUT_MS),
    });
    if (!res.ok) {
        const text = (await res.text().catch(() => '')).slice(0, 200);
        throw new Error(`Push failed HTTP ${res.status}: ${text}`);
    }
    return res.status;
}

function logInfo(msg) {
    console.log(`[${new Date().toISOString()}] ${msg}`);
}

function logError(msg) {
    console.error(`[${new Date().toISOString()}] ERROR: ${msg}`);
}

async function runOnce(sdk, opts) {
    const t0 = Date.now();
    const raw = await sdk.fetchDeviceToken({
        usingCachedMessage: !opts.noCache,
        includesOutdatedMessage: false,
        includesDeviceInfo: true,
        timeoutMs: DEFAULT_TIMEOUT_MS,
    });
    const tok = validateToken(raw);
    const byteLen = Buffer.byteLength(tok, 'utf8');
    const prefix = tok.slice(0, 8);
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
        const status = await pushToken(opts.pushUrl, opts.apiKey, tok);
        sinks.push(`push=${status}`);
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
    logInfo(`loaded turing-sdk from ${sdkDir} (channel=${channelId} product=${opts.productName}/${productVersion})`);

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

main().catch((err) => {
    logError(err && err.message ? err.message : String(err));
    process.exit(1);
});
