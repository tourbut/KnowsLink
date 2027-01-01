# Reproducible development checks; every failure stops its target.
.PHONY: test-plugin-puller install lint lint-go lint-adapters lint-config test build verify verify-runtime verify-mvp generate schema plugin verify-grok-plugin test-go test-adapters test-shell-guard test-autosetup test-orca-plugin test-web test-mcp test-claude-mod test-claude-channel fmt

install:
	go mod download
	npm ci --prefix adapters

# The groups only read the tree (config also writes __pycache__ and temp dirs); -j runs them together and a failed group fails the target.
lint:
	$(MAKE) -j3 --output-sync=target lint-go lint-adapters lint-config

fmt:
	$$(go env GOROOT)/bin/gofmt -w cmd internal

lint-go:
	@set -eu; files="$$( $$(go env GOROOT)/bin/gofmt -l cmd internal)"; \
	if [ -n "$$files" ]; then printf 'Go formatting violations:\n%s\nFix: make fmt (Windows: python3 scripts/make.py fmt)\n' "$$files"; exit 1; fi
	go vet ./cmd/... ./internal/...
	go vet -tags=integration,approvalfixture,autosetupfixture,browser,connectfixture,landingfixture,langfixture,namesfixture,orcafixture,receiptfixture ./cmd/... ./internal/...
	go mod verify

lint-adapters:
	npm run check --prefix adapters

lint-config:
	npm exec --prefix adapters -- prettier --check compose.yaml sqlc.yaml
	python3 scripts/check_compose.py
	python3 scripts/check_public_ingress.py
	bash deploy/knowslink/test_public_config.sh
	bash deploy/knowslink/test_beta_up.sh
	sh -n scripts/install_bot_mcp.sh
	python3 -m compileall -q -f scripts deploy

# The groups are independent (own temp dirs, port 0); -j runs them together and a failed group fails the target.
test:
	$(MAKE) -j10 --output-sync=target test-go test-adapters test-shell-guard test-autosetup test-plugin-puller test-orca-plugin test-web test-mcp test-claude-mod test-claude-channel

test-orca-plugin:
	@if [ -n "$$ORCA_APP_VERSION" ] && command -v orca >/dev/null 2>&1; then orca plugin test orca-plugin --json; else echo 'skip test-orca-plugin: orca CLI not on PATH'; fi

# Builds web/dist as the Dockerfile does, then checks every built name against the public ingress rule (WEB-ASSET-404-001).
test-web:
	cd web && npm run build && node --test test/*.test.js
	python3 scripts/check_public_ingress.py --dist web/dist

# cd, not --manifest-path: rustup reads mcp/rust-toolchain.toml from the working directory.
test-mcp:
	@if command -v cargo >/dev/null 2>&1; then cd mcp && cargo test --locked; else echo 'skip test-mcp: cargo not on PATH'; fi

test-claude-channel:
	node --test claude-channel/server.test.mjs

test-claude-mod:
	python3 scripts/test_claude_mod.py

test-plugin-puller:
	python3 deploy/knowslink/test_pull_plugin.py
	python3 deploy/knowslink/test_verify_webui.py

test-go:
	go test -race ./cmd/... ./internal/...

test-adapters:
	npm test --prefix adapters

test-shell-guard:
	python3 scripts/test_shell_guard.py

test-autosetup:
	@set -eu; for t in scripts/autosetup/test_*.py; do echo "== $$t"; python3 "$$t"; done

build:
	mkdir -p build
	go build -trimpath -o build/relay ./cmd/relay
	go build -trimpath -o build/migrate ./cmd/migrate
	npm run build --prefix adapters

verify:
	python3 scripts/verify_setup.py

verify-runtime: build
	python3 scripts/verify_runtime.py

# Actual business SQL is generated with pinned sqlc.
generate:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate

# The browser tests open web/dist, so it is built from the current source first.
verify-mvp: build
	cd web && npm run build
	python3 scripts/verify_mvp.py

schema:
	python3 scripts/schema.py

plugin: build
	python3 scripts/package_plugin.py --verify

verify-grok-plugin: plugin
	python3 scripts/verify_grok_plugin.py
