.PHONY: types web inventory build test e2e check

INVENTORY_TARGETS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64

types:
	go tool tygo generate

web: types
	cd web && npm ci && npm run build

inventory:
	@for t in $(INVENTORY_TARGETS); do \
		os=$${t%/*}; arch=$${t#*/}; out=agent-inventory-$$os-$$arch; [ $$os = windows ] && out=$$out.exe; \
		(cd agent-inventory && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags='-s -w' -o ../internal/inventory/bin/$$out .) && \
		gzip -9nf internal/inventory/bin/$$out || exit 1; \
	done

build: web inventory
	go build -o myelin ./cmd/myelin

test:
	go vet ./... && go test ./...
	cd agent-inventory && go vet ./... && go test ./...
	cd web && npm test

e2e:
	cd web && npm ci && npx playwright install chromium && npm run e2e

check: web
	@test -z "$$(git status --porcelain -- internal/web/dist web/src/api/types.ts)" || { git status --short -- internal/web/dist web/src/api/types.ts; echo "generated files are stale: commit the output of make web"; exit 1; }
