# Generate the site with the same locked search bundle locally and in CI.
.PHONY: build setup serve check

build: node_modules/.package-lock.json
	hugo --cleanDestinationDir --panicOnWarning --printPathWarnings

node_modules/.package-lock.json: package-lock.json package.json
	npm ci --ignore-scripts --no-audit --no-fund

setup: node_modules/.package-lock.json
	npx --no-install playwright install chromium --only-shell $(PLAYWRIGHT_FLAGS)

serve: node_modules/.package-lock.json
	hugo server --disableFastRender

check: build
	go -C tests vet -mod=readonly ./...
	go -C tests test -mod=readonly -count=1 -v ./...
	node tests/browser.mjs
