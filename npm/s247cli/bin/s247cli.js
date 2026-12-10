#!/usr/bin/env node
'use strict';

const {spawn} = require('node:child_process');
const os = require('node:os');
const {ensureBinary} = require('../lib/install.js');

const FORWARDED_SIGNALS = ['SIGINT', 'SIGTERM', 'SIGHUP'];

async function main() {
	// stdout is the CLI's data channel, so progress messages go to stderr.
	const binary = await ensureBinary();
	const child = spawn(binary, process.argv.slice(2), {stdio: 'inherit'});

	for (const signal of FORWARDED_SIGNALS) {
		process.on(signal, () => child.kill(signal));
	}

	child.on('error', error => {
		console.error(`Failed to run ${binary}: ${error.message}`);
		process.exit(1);
	});

	child.on('exit', (code, signal) => {
		if (signal) {
			for (const forwarded of FORWARDED_SIGNALS) {
				process.removeAllListeners(forwarded);
			}

			process.exitCode = 128 + (os.constants.signals[signal] ?? 0);
			process.kill(process.pid, signal);
			return;
		}

		process.exit(code ?? 1);
	});
}

main().catch(error => {
	console.error(`s247cli: ${error.message}`);
	process.exit(1);
});
