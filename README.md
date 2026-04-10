# MySQL CLI Tool 🐬

一个基于 Go 语言开发的**万能数据库管理工具**，提供友好的交互式命令行体验，支持自适应任意表结构的增删改查操作。

## ✨ 核心特性

- 🎯 **智能自适应**：自动发现表结构，无需预定义 schema
- 📊 **交互式向导**：所有修改操作采用向导模式，降低出错率
- 📄 **分页查询**：支持灵活的分页和批量查询
- 🔢 **批量操作**：批量更新、批量删除，支持条件选择
- 💾 **导入导出**：支持 CSV/JSON 格式的数据导入导出
- ⚙️ **灵活启动**：支持命令行参数、环境变量、交互式三种启动方式
- 🔒 **安全保护**：参数化查询防 SQL 注入，重要操作二次确认

---

## 🚀 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库连接

**方式一：环境变量**

```bash
export DB_USER=root
export DB_PASSWORD=your_password
export DB_HOST=localhost
export DB_PORT=3306
export DB_NAME=your_database
```

**方式二：命令行参数**

```bash
mysql-cli -u root -p your_password -d your_database
```

**方式三：`.env` 文件**（推荐）

```bash
cp .env.example .env
# 编辑 .env 文件，填入你的数据库信息
```

### 3. 编译运行

```bash
go build -o mysql-cli
./mysql-cli
```

---

## 📖 使用指南

### 启动方式

#### 1. 交互式启动（默认）

```bash
mysql-cli
# 启动后会列出所有表，让你选择要操作的表
```

#### 2. 指定表启动

```bash
# 直接切换到指定表
mysql-cli -t users

# 指定数据库和表
mysql-cli -d test -t products

# 完整参数组合
mysql-cli -u root -p secret -d production -t orders
```

#### 3. 自动选择表

```bash
# 自动选择第一个表（适合脚本调用）
mysql-cli -a

# 组合使用
mysql-cli -u root -d mydb -a
```

### 启动参数说明

| 参数 | 简写 | 说明 | 默认值 |
|------|------|------|--------|
| `-user` | `-u` | 数据库用户名 | `root` |
| `-password` | `-p` | 数据库密码 | 空 |
| `-host` | - | 数据库主机 | `localhost` |
| `-port` | - | 数据库端口 | `3306` |
| `-database` | `-d` | 数据库名称 | `models` |
| `-table` | `-t` | 启动时直接切换到指定表 | - |
| `-auto-table` | `-a` | 自动选择第一个表 | `false` |
| `-help` | `-h` | 显示帮助信息 | - |

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `DB_USER` | 数据库用户名 | `root` |
| `DB_PASSWORD` | 数据库密码 | `` |
| `DB_HOST` | 数据库主机 | `localhost` |
| `DB_PORT` | 数据库端口 | `3306` |
| `DB_NAME` | 数据库名称 | `models` |

**优先级**：命令行参数 > 环境变量 > 默认值

---

## 🛠️ 交互命令

启动后输入 `help` 查看所有可用命令：

### 表管理

| 命令 | 说明 | 示例 |
|------|------|------|
| `tables` / `switch` | 列出所有表并切换 | `tables` |
| `desc` | 显示当前表结构 | `desc` |

### 数据查询

| 命令 | 说明 | 示例 |
|------|------|------|
| `list` | 列出当前表记录 | `list` |
| `list --page 2 --limit 50` | 分页查询 | `list -p 2 -l 50` |
| `list --all` | 显示全部记录 | `list -a` |
| `search <列> <关键字>` | 模糊查询 | `search username alice` |
| `get <id>` | 查看单条记录 | `get 123` |

### 数据操作

| 命令 | 说明 | 示例 |
|------|------|------|
| `add` | 向导式新增记录 | `add` |
| `update` | 向导式修改单条记录 | `update` |
| `batch-update` | 批量修改记录 | `batch-update` |
| `delete <id>` | 删除单条记录 | `delete 123` |
| `batch-delete <ids>` | 批量删除记录 | `batch-delete 1,2,3` |

### 导入导出

| 命令 | 说明 | 示例 |
|------|------|------|
| `export` | 导出当前表数据 | `export` |
| `export --format json` | 导出为 JSON | `export -f json` |
| `export --file backup.csv` | 指定文件名 | `export -o backup.csv` |
| `export --all` | 导出全部记录 | `export -a` |
| `import <文件>` | 导入数据 | `import data.csv` |
| `import --dry-run` | 预览导入 | `import data.json --dry-run` |

### 其他

| 命令 | 说明 |
|------|------|
| `help` | 显示帮助信息 |
| `exit` / `quit` | 退出程序 |

---

## 📚 详细使用示例

### 1. 分页查询

```bash
# 默认显示前 100 条
users> list

# 第 2 页，每页 50 条
users> list --page 2 --limit 50

# 显示全部记录（超过 1000 条会提示确认）
users> list --all
```

**输出示例：**
```
表 users 的记录 (第 2/10 页，共 1000 条):
----------------------------------------------------------------------------------------------------
id                username            email               created_at
----------------------------------------------------------------------------------------------------
101               charlie             charlie@example.com 2024-01-10 09:00:00
102               david               david@example.com   2024-01-10 10:00:00
...
共 1000 条记录 (显示 51-100 条)

💡 提示：使用 `list --page <页码> --limit <每页条数>` 翻页
     示例：list --page 3 --limit 50  |  list --all
```

### 2. 批量更新

```bash
# 方式 1：指定 ID 列表
users> batch-update
选择列：status
新值：inactive
选择记录方式：1 (输入 ID 列表)
ID 列表：1,2,3,4,5
确认批量修改？(y/N): y
✅ 批量更新成功，影响了 5 条记录

# 方式 2：条件查询
users> batch-update
选择列：status
新值：inactive
选择记录方式：2 (条件查询)
条件：last_login < 2024-01-01
找到 123 条符合条件的记录
确认批量修改？(y/N): y
✅ 批量更新成功，影响了 123 条记录
```

### 3. 批量删除

```bash
users> batch-delete 1,2,3,4,5
⚠️ 确定批量删除 5 条记录吗？(ID: 1,2,3,4,5)
此操作不可恢复！(y/N): y
✅ 批量删除成功，删除了 5 条记录
```

### 4. 导出数据

```bash
# 导出为 CSV（默认）
users> export
✅ 导出成功： 150 条记录到 users.csv (CSV 格式)

# 导出为 JSON
users> export --format json
✅ 导出成功： 150 条记录到 users.json (JSON 格式)

# 指定文件名
users> export --file backup.csv
✅ 导出成功： 150 条记录到 backup.csv (CSV 格式)

# 导出全部记录
users> export --all
✅ 导出成功： 1000 条记录到 users.csv (CSV 格式)
```

### 5. 导入数据

```bash
# 自动检测格式
users> import data.csv
📄 发现 100 条记录
✅ 导入完成：成功 98 条，失败 2 条

# 预览导入（不实际写入）
users> import backup.json --dry-run
📄 发现 50 条记录
🔍 预览导入数据:
  记录 1: {id: 1, name: "Alice", email: "alice@example.com"}
  记录 2: {id: 2, name: "Bob", email: "bob@example.com"}
  ...
确认导入？(y/N): y
✅ 导入完成：成功 50 条，失败 0 条

# 手动指定格式
users> import data.txt --format csv
```

### 6. 向导式新增

```bash
users> add
📝 新增记录 (输入值，留空表示 NULL):
username (varchar): charlie
email (varchar): charlie@example.com
age (int): 25
created_at (datetime): 2024-01-15 10:00:00
✅ 插入成功，新记录 ID: 151
```

### 7. 向导式修改

```bash
users> update
# 先列出记录
...
请输入要修改的记录的 id 值：151

当前记录内容:
 id (int): 151
 username (varchar): charlie
 email (varchar): charlie@example.com
 age (int): 25

请输入要修改的列名：email
当前值：charlie@example.com
新值 (留空设为 NULL): charlie_new@example.com

即将更新 email = charlie_new@example.com (原值：charlie@example.com)
确认修改？(y/N): y
✅ 更新成功
```

---

## 🔒 安全特性

- ✅ **参数化查询**：所有 SQL 查询使用参数化，防止 SQL 注入
- ✅ **二次确认**：删除、批量操作等危险操作需要确认
- ✅ **大数量保护**：导出/查询超过 10000 条需二次确认
- ✅ **主键保护**：禁止批量修改主键列
- ✅ **错误隔离**：批量导入时单条失败不影响其他记录

---

## 📁 项目结构

```
mysql-cli-tool/
├── main.go           # 主程序
├── go.mod            # Go 模块定义
├── go.sum            # 依赖校验
├── .env.example      # 环境变量模板
├── .gitignore        # Git 忽略配置
├── README.md         # 项目说明（本文件）
└── docs/
    └── DESIGN.md     # 设计文档
```

---

## 🛠️ 开发

### 编译

```bash
go build -o mysql-cli
```

### 运行测试

```bash
go run main.go
```

### 运行带参数测试

```bash
go run main.go -u root -p secret -d test -t users
```

---

## 📝 注意事项

- ⚠️ **删除操作不可恢复**，执行前会要求确认
- 🚫 **不建议修改主键列**，建议使用删除 + 新增
- 📊 **list 命令默认限制 100 条**，避免数据量过大
- 🔐 **生产环境请勿将 `.env` 文件提交到版本控制**
- 💡 **大数量导出/查询**（>10000）建议分批进行

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---

## 📄 许可证

MIT License

---

## 🙏 致谢

- 使用 `go-sql-driver/mysql` 作为 MySQL 驱动
- 灵感来源于 MySQL 命令行客户端

---

*最后更新：2026-04-10*
*版本：1.0.0*
