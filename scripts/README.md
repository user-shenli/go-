# Scripts 目录说明

本目录包含项目的各种自动化脚本。

## Swagger + Apifox 相关脚本

### 1. update-swagger.bat / update-swagger.sh
生成 Swagger API 文档

**用法**：
```bash
# Windows
scripts\update-swagger.bat

# Linux/Mac
./scripts/update-swagger.sh
```

**功能**：
- 从代码注释生成 Swagger 文档
- 生成文件：`docs/swagger.json`, `docs/swagger.yaml`, `docs/docs.go`

### 2. update-apifox.bat / update-apifox.sh
上传 Swagger 文档到 Apifox

**用法**：
```bash
# Windows
scripts\update-apifox.bat

# Linux/Mac
./scripts/update-apifox.sh
```

**功能**：
- 读取 `.apifox.config` 配置
- 使用 Apifox API 上传文档
- 首次使用会提示配置项目 ID 和 Token

### 3. auto-update.bat / auto-update.sh
一键生成并上传

**用法**：
```bash
# Windows
scripts\auto-update.bat

# Linux/Mac
./scripts/auto-update.sh
```

**功能**：
- 自动执行 update-swagger
- 自动执行 update-apifox
- 一步完成文档更新

### 4. pre-commit / pre-commit.bat
Git 提交钩子

**用法**：
```bash
# 安装 hook
make install-hooks

# 或手动复制
cp scripts/pre-commit .git/hooks/pre-commit  # Linux/Mac
copy scripts\pre-commit.bat .git\hooks\pre-commit  # Windows
```

**功能**：
- 检测 API 代码变更
- 自动生成最新 Swagger 文档
- 将文档添加到提交中

## 数据库相关脚本

### schema.sql
数据库表结构定义

**用法**：
```bash
# 方法 1: 使用 Make
make init-db

# 方法 2: 直接执行
mysql -u root -p < scripts/schema.sql
```

## 推荐工作流

### 开发阶段
```bash
# 1. 修改 API 代码
# 2. 添加/更新 Swagger 注释
# 3. 测试 API
# 4. 生成文档
make swagger

# 5. 查看文档（可选）
# 访问 http://localhost:8080/swagger/index.html
```

### 提交代码
```bash
# 如果安装了 Git hooks，文档会自动生成
git add .
git commit -m "feat: 添加新接口"

# 提交后上传到 Apifox
make apifox
```

### 快速更新
```bash
# 一键完成生成和上传
make update-docs
```

## 常见问题

### Windows 环境

如果遇到 `.bat` 脚本执行失败，可能需要：
1. 确保在 cmd 或 PowerShell 中运行
2. 检查 swag 和 curl 是否在 PATH 中

### Linux/Mac 环境

如果遇到 `.sh` 脚本权限问题：
```bash
chmod +x scripts/*.sh
```

### Apifox 配置

配置文件 `.apifox.config` 示例：
```
PROJECT_ID=your_project_id
API_TOKEN=your_api_token
```

**重要**：不要将此文件提交到 Git！
