'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {execFileSync} = require('node:child_process');
const {
	CHECKSUMS_FILE, platformFor, archiveName, downloadUrl,
} = require('./platforms.js');

const VENDOR_DIR = path.join(__dirname, '..', 'vendor');

function packageVersion() {
	return require('../package.json').version;
}

function binaryPath(entry = platformFor()) {
	return path.join(VENDOR_DIR, entry.binary);
}

async function fetchBuffer(url) {
	const response = await fetch(url, {redirect: 'follow'});
	if (!response.ok) {
		throw new Error(`download failed (${response.status}): ${url}`);
	}

	return Buffer.from(await response.arrayBuffer());
}

// Returns the expected SHA-256 of `file` from checksums.txt ("<hash>  <file>" lines).
function expectedChecksum(checksumsText, file) {
	for (const line of checksumsText.split(/\r?\n/)) {
		const [hash, name] = line.trim().split(/\s+/);
		if (name === file) {
			return hash.toLowerCase();
		}
	}

	throw new Error(`${file} is not listed in ${CHECKSUMS_FILE}`);
}

function sha256(buffer) {
	return crypto.createHash('sha256').update(buffer).digest('hex');
}

// Downloads the release archive for this platform, verifies it against the
// release checksums.txt, and unpacks the binary into vendor/.
async function ensureBinary({version = packageVersion(), entry = platformFor(), log = console.error} = {}) {
	const target = binaryPath(entry);
	if (fs.existsSync(target)) {
		return target;
	}

	const file = archiveName(version, entry);
	log(`s247cli: downloading ${file}`);
	const [archive, checksums] = await Promise.all([
		fetchBuffer(downloadUrl(version, file)),
		fetchBuffer(downloadUrl(version, CHECKSUMS_FILE)),
	]);

	const want = expectedChecksum(checksums.toString('utf8'), file);
	const got = sha256(archive);
	if (got !== want) {
		throw new Error(`SHA-256 mismatch for ${file} (expected ${want}, got ${got})`);
	}

	const work = fs.mkdtempSync(path.join(os.tmpdir(), 's247cli-'));
	try {
		const archivePath = path.join(work, file);
		fs.writeFileSync(archivePath, archive);
		// bsdtar (macOS, Windows 10+) and GNU tar both unpack .tar.gz; bsdtar also unpacks .zip.
		execFileSync('tar', ['-xf', archivePath, '-C', work, entry.binary], {stdio: 'ignore'});
		fs.mkdirSync(VENDOR_DIR, {recursive: true});
		fs.copyFileSync(path.join(work, entry.binary), `${target}.new`);
		fs.chmodSync(`${target}.new`, 0o755);
		fs.renameSync(`${target}.new`, target);
	} finally {
		fs.rmSync(work, {recursive: true, force: true});
	}

	log('s247cli: SHA-256 verified, installed');
	return target;
}

module.exports = {
	VENDOR_DIR, binaryPath, ensureBinary, expectedChecksum, sha256,
};
