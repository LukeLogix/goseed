# Winner Spider - Makefile

# =====================
# Build
# =====================

# 编译迁移辅助工具
bin/migrate-helper: cmd/migrate/main.go internal/config/*.go internal/database/*.go
	@mkdir -p bin
	go build -o bin/migrate-helper cmd/migrate/main.go

# 编译所有工具
.PHONY: build-tools
build-tools: bin/migrate-helper

# 清理编译产物
.PHONY: clean
clean:
	rm -rf bin/

# =====================
# Database Migration
# =====================

# 安装 migrate CLI 工具
.PHONY: install-migrate
install-migrate:
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# 创建新迁移文件 (格式: yyyymmddhhiiss001_name)
.PHONY: migrate-create
migrate-create:
	@read -p "迁移名称: " name; \
	timestamp=$$(date +%Y%m%d%H%M%S)001; \
	touch "migrations/$${timestamp}_$${name}.up.sql" "migrations/$${timestamp}_$${name}.down.sql"; \
	echo "Created: migrations/$${timestamp}_$${name}.up.sql"; \
	echo "Created: migrations/$${timestamp}_$${name}.down.sql"

# 执行所有待处理迁移
.PHONY: migrate-up
migrate-up: bin/migrate-helper
	migrate -path migrations -database "$$(./bin/migrate-helper --url)" up

# 回滚上一个迁移
.PHONY: migrate-down
migrate-down: bin/migrate-helper
	migrate -path migrations -database "$$(./bin/migrate-helper --url)" down 1

# 回滚所有迁移
.PHONY: migrate-reset
migrate-reset: bin/migrate-helper
	migrate -path migrations -database "$$(./bin/migrate-helper --url)" down

# 查看当前版本
.PHONY: migrate-version
migrate-version: bin/migrate-helper
	migrate -path migrations -database "$$(./bin/migrate-helper --url)" version

# 强制设置版本（恢复用）
.PHONY: migrate-force
migrate-force: bin/migrate-helper
	@read -p "版本号: " version; \
	migrate -path migrations -database "$$(./bin/migrate-helper --url)" force $$version

# =====================
# ETCD Configuration
# =====================

# 将配置写入/更新 etcd
.PHONY: etcd-put
etcd-put:
	@APP_NAME=$$(grep '^APP_NAME=' .env | cut -d '=' -f2); \
	APP_ENV=$$(grep '^APP_ENV=' .env | cut -d '=' -f2); \
	ETCD_HOST=$$(grep '^ETCD_HOST=' .env | cut -d '=' -f2); \
	ETCD_PORT=$$(grep '^ETCD_PORT=' .env | cut -d '=' -f2); \
	KEY="/$$APP_NAME/$$APP_ENV"; \
	ENDPOINT="$$ETCD_HOST:$$ETCD_PORT"; \
	echo "Putting config to etcd: $$KEY"; \
	etcdctl --endpoints=$$ENDPOINT put "$$KEY" "$$(cat etcd-env.example.json)"
