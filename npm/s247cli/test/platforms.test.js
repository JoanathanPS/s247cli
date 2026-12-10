'use strict';

const test = require('node:test');
const assert = require('node:assert');
const {platformFor, archiveName, downloadUrl} = require('../lib/platforms.js');
const {expectedChecksum, sha256} = require('../lib/install.js');

test('archive names follow the release assets', () => {
	assert.strictEqual(archiveName('0.1.0', platformFor('linux', 'x64')), 's247cli_0.1.0_linux_amd64.tar.gz');
	assert.strictEqual(archiveName('0.1.0', platformFor('darwin', 'arm64')), 's247cli_0.1.0_darwin_arm64.tar.gz');
	assert.strictEqual(archiveName('0.1.0', platformFor('win32', 'x64')), 's247cli_0.1.0_windows_amd64.zip');
});

test('download url uses the v tag', () => {
	assert.strictEqual(
		downloadUrl('0.1.0', 'checksums.txt'),
		'https://github.com/JoanathanPS/s247cli/releases/download/v0.1.0/checksums.txt',
	);
});

test('unsupported platform throws', () => {
	assert.throws(() => platformFor('freebsd', 'x64'), /no release binary/);
});

test('checksum lookup and mismatch detection', () => {
	const text = `${sha256(Buffer.from('a'))}  one.tar.gz\n${sha256(Buffer.from('b'))}  two.tar.gz\n`;
	assert.strictEqual(expectedChecksum(text, 'two.tar.gz'), sha256(Buffer.from('b')));
	assert.throws(() => expectedChecksum(text, 'missing.zip'), /not listed/);
});
