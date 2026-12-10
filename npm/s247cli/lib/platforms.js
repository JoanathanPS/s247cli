'use strict';

// Must match name_template and the build matrix in .goreleaser.yaml.
// TestNPMWrapperMatchesGoreleaser checks this file.
const ARCHIVE_TEMPLATE = 's247cli_{version}_{os}_{arch}';
const URL_TEMPLATE = 'https://github.com/JoanathanPS/s247cli/releases/download/v{version}/{file}';
const CHECKSUMS_FILE = 'checksums.txt';

const PLATFORMS = {
	'darwin-arm64': {os: 'darwin', arch: 'arm64', ext: 'tar.gz', binary: 's247cli'},
	'darwin-x64': {os: 'darwin', arch: 'amd64', ext: 'tar.gz', binary: 's247cli'},
	'linux-arm64': {os: 'linux', arch: 'arm64', ext: 'tar.gz', binary: 's247cli'},
	'linux-x64': {os: 'linux', arch: 'amd64', ext: 'tar.gz', binary: 's247cli'},
	'win32-arm64': {os: 'windows', arch: 'arm64', ext: 'zip', binary: 's247cli.exe'},
	'win32-x64': {os: 'windows', arch: 'amd64', ext: 'zip', binary: 's247cli.exe'},
};

function fill(template, values) {
	return template.replace(/\{(\w+)\}/g, (_, key) => values[key]);
}

function platformFor(platform = process.platform, arch = process.arch) {
	const key = `${platform}-${arch}`;
	const entry = PLATFORMS[key];
	if (!entry) {
		throw new Error(
			`s247cli has no release binary for ${key}. Supported: ${Object.keys(PLATFORMS).join(', ')}.`,
		);
	}

	return entry;
}

function archiveName(version, entry) {
	return `${fill(ARCHIVE_TEMPLATE, {version, os: entry.os, arch: entry.arch})}.${entry.ext}`;
}

function downloadUrl(version, file) {
	return fill(URL_TEMPLATE, {version, file});
}

module.exports = {
	ARCHIVE_TEMPLATE,
	URL_TEMPLATE,
	CHECKSUMS_FILE,
	PLATFORMS,
	platformFor,
	archiveName,
	downloadUrl,
};
