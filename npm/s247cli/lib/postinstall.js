'use strict';

const {ensureBinary} = require('./install.js');

// A failed download must not break `npm install`; the launcher retries on first run.
ensureBinary().catch(error => {
	console.error(`s247cli: could not fetch the binary now (${error.message}). It will be tried again on first run.`);
});
