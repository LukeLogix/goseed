# Winner Spider - Makefile

# =====================
# Database Migration
# =====================

# 安装 migrate CLI 工具
.PHONY: install-migrate
install-migrate:
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# 创建新迁移文件
.PHONY: migrate-create
migrate-create:
	@read -p "迁移名称: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# 执行所有待处理迁移
.PHONY: migrate-up
migrate-up:
	migrate -path migrations -database "$$(go run cmd/migrate/main.go --url)" up

# 回滚上一个迁移
.PHONY: migrate-down
migrate-down:
	migrate -path migrations -database "$$(go run cmd/migrate/main.go --url)" down 1

# 回滚所有迁移
.PHONY: migrate-reset
migrate-reset:
	migrate -path migrations -database "$$(go run cmd/migrate/main.go --url)" down

# 查看当前版本
.PHONY: migrate-version
migrate-version:
	migrate -path migrations -database "$$(go run cmd/migrate/main.go --url)" version

# 强制设置版本（恢复用）
.PHONY: migrate-force
migrate-force:
	@read -p "版本号: " version; \
	migrate -path migrations -database "$$(go run cmd/migrate/main.go --url)" force $$version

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
